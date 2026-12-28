<?php

namespace App\Services\License;

use App\Exceptions\FailedToActivateLicenseException;
use App\Http\Integrations\LemonSqueezy\LemonSqueezyConnector;
use App\Http\Integrations\LemonSqueezy\Requests\ActivateLicenseRequest;
use App\Http\Integrations\LemonSqueezy\Requests\DeactivateLicenseRequest;
use App\Http\Integrations\LemonSqueezy\Requests\ValidateLicenseRequest;
use App\Models\License;
use App\Services\License\Contracts\LicenseServiceInterface;
use App\Values\License\LicenseInstance;
use App\Values\License\LicenseMeta;
use App\Values\License\LicenseStatus;
use Illuminate\Container\Attributes\Config;
use Illuminate\Contracts\Encryption\DecryptException;
use Illuminate\Http\Response;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Log;
use Saloon\Exceptions\Request\FatalRequestException;
use Saloon\Exceptions\Request\RequestException;
use Throwable;

// @mago-ignore lint:cyclomatic-complexity
class LicenseService implements LicenseServiceInterface
{
    private const int UNKNOWN_STATUS_CACHE_TTL_IN_MINUTES = 15;
    private const int GRACE_PERIOD_IN_DAYS = 30;

    private ?LicenseStatus $resolvedStatus = null;

    public function __construct(
        private readonly LemonSqueezyConnector $connector,
        #[Config('app.key')]
        private readonly ?string $hashSalt = null,
    ) {}

    public function activate(string $key): License
    {
        try {
            $result = $this->connector->send(new ActivateLicenseRequest($key))->object();

            if ($result->meta->store_id !== config('lemonsqueezy.store_id')) {
                throw new FailedToActivateLicenseException('This license key is not from Koel’s official store.');
            }

            $license = $this->updateOrCreateLicenseFromApiResponseBody($result);
            $this->resolvedStatus = self::cacheStatus(LicenseStatus::valid($license));

            return $license;
        } catch (RequestException $e) {
            throw FailedToActivateLicenseException::fromRequestException($e);
        } catch (Throwable $e) {
            Log::error($e);
            throw FailedToActivateLicenseException::fromThrowable($e);
        }
    }

    public function deactivate(License $license): void
    {
        try {
            $result = $this->connector->send(new DeactivateLicenseRequest($license))->object();

            if ($result->deactivated) {
                $this->deleteLicense($license);
            }
        } catch (RequestException $e) {
            if ($e->getStatus() === Response::HTTP_NOT_FOUND) {
                // The instance ID was not found. The license record must be a leftover from an erroneous attempt.
                $this->deleteLicense($license);

                return;
            }

            throw FailedToActivateLicenseException::fromRequestException($e);
        } catch (Throwable $e) {
            Log::error($e);
            throw $e;
        }
    }

    public function getStatus(bool $checkCache = true): LicenseStatus
    {
        if (!$checkCache || !$this->resolvedStatus) {
            $this->resolvedStatus = $this->resolveStatus($checkCache);
        }

        return $this->resolvedStatus;
    }

    private function resolveStatus(bool $checkCache): LicenseStatus
    {
        if ($checkCache && Cache::has('license_status')) {
            return Cache::get('license_status');
        }

        /** @var ?License $license */
        $license = License::query()->latest()->first();

        if (!$license) {
            return LicenseStatus::noLicense();
        }

        try {
            $result = $this->connector->send(new ValidateLicenseRequest($license))->object();
            $updatedLicense = $this->updateOrCreateLicenseFromApiResponseBody($result);

            return self::cacheStatus(LicenseStatus::valid($updatedLicense));
        } catch (RequestException $e) {
            if ($e->getStatus() === Response::HTTP_BAD_REQUEST || $e->getStatus() === Response::HTTP_NOT_FOUND) {
                $license->update(['last_validated_at' => null]);

                return self::cacheStatus(LicenseStatus::invalid($license));
            }

            Log::error($e);

            return self::cacheUnknownStatus($license);
        } catch (FatalRequestException $e) {
            Log::error($e);

            return self::cacheUnknownStatus($license);
        } catch (DecryptException) {
            // the license key has been tampered with somehow
            return self::cacheStatus(LicenseStatus::invalid($license));
        } catch (Throwable $e) {
            Log::error($e);

            return self::makeUnknownStatus($license);
        }
    }

    /** @noinspection PhpIncompatibleReturnTypeInspection */
    private function updateOrCreateLicenseFromApiResponseBody(object $body): License
    {
        return License::query()->updateOrCreate([
            'hash' => sha1($body->license_key->key . $this->hashSalt),
        ], [
            'key' => $body->license_key->key,
            'instance' => LicenseInstance::fromJsonObject($body->instance),
            'meta' => LicenseMeta::fromJson($body->meta),
            'created_at' => $body->license_key->created_at,
            'expires_at' => $body->license_key->expires_at,
            'last_validated_at' => now(),
        ]);
    }

    private function deleteLicense(License $license): void
    {
        $license->delete();
        Cache::delete('license_status');
        $this->resolvedStatus = null;
    }

    private static function cacheStatus(LicenseStatus $status): LicenseStatus
    {
        Cache::put('license_status', $status, now()->addWeek());

        return $status;
    }

    /**
     * Cached only briefly: the validation service is expected back, and until it is, every
     * uncached call blocks the request for the full HTTP timeout.
     */
    private static function cacheUnknownStatus(License $license): LicenseStatus
    {
        $status = self::makeUnknownStatus($license);

        Cache::put('license_status', $status, now()->addMinutes(self::UNKNOWN_STATUS_CACHE_TTL_IN_MINUTES));

        return $status;
    }

    private static function makeUnknownStatus(License $license): LicenseStatus
    {
        $withinGracePeriod = $license->last_validated_at?->isAfter(now()->subDays(self::GRACE_PERIOD_IN_DAYS));

        return $withinGracePeriod ? LicenseStatus::valid($license) : LicenseStatus::unknown($license);
    }

    public function isPlus(): bool
    {
        return $this->getStatus()->isValid();
    }

    public function isCommunity(): bool
    {
        return !$this->isPlus();
    }
}
