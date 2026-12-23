<?php

namespace App\Providers;

use Illuminate\Database\Eloquent\Builder;
use Illuminate\Database\Eloquent\Collection as EloquentCollection;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Http\UploadedFile;
use Illuminate\Support\Collection;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\File;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\Schema;
use Illuminate\Support\ServiceProvider;
use Illuminate\Testing\TestResponse;

class MacroProvider extends ServiceProvider
{
    public const int WHERE_IN_CHUNK_SIZE = 500;

    public function boot(): void
    {
        Collection::macro('orderByArray', function (array $orderBy, string $key = 'id') {
            /** @var Collection $this */
            $positions = array_flip(array_values(array_unique($orderBy)));

            return $this->sortBy(static fn ($item): ?int => $positions[$item->{$key}] ?? null)->values();
        });

        Builder::macro('getWhereInChunks', function (
            string $column,
            array $values,
            int $chunkSize = MacroProvider::WHERE_IN_CHUNK_SIZE,
        ): EloquentCollection {
            /** @var Builder $this */
            $models = collect(array_unique($values))
                ->chunk($chunkSize)
                ->flatMap(fn (Collection $chunk): EloquentCollection => (clone $this)->whereIn($column, $chunk)->get());

            return $this->getModel()->newCollection($models->all());
        });

        Builder::macro('countWhereInChunks', function (
            string $column,
            array $values,
            int $chunkSize = MacroProvider::WHERE_IN_CHUNK_SIZE,
        ): int {
            /** @var Builder $this */
            return collect(array_unique($values))
                ->chunk($chunkSize)
                ->sum(fn (Collection $chunk): int => (clone $this)->whereIn($column, $chunk)->count());
        });

        Builder::macro('logSql', function (): Builder {
            /** @var Builder $this */
            Log::info($this->toSql());

            return $this;
        });

        // @mago-ignore lint:prefer-static-closure
        DB::macro('dropForeignKeyIfExists', function (string $table, string $column): void {
            $driver = DB::getDriverName();

            if (!in_array($driver, ['mysql', 'mariadb', 'pgsql'], true)) {
                if (!app()->runningUnitTests()) {
                    Log::warning("No drop FK logic for driver $driver");
                }

                return;
            }

            if (in_array($driver, ['mysql', 'mariadb'], true)) {
                $constraint = DB::table('information_schema.KEY_COLUMN_USAGE')
                    ->select('CONSTRAINT_NAME')
                    ->where('TABLE_SCHEMA', DB::getDatabaseName())
                    ->where('TABLE_NAME', $table)
                    ->where('COLUMN_NAME', $column)
                    ->whereNotNull('REFERENCED_TABLE_NAME')
                    ->first();
            } else {
                $constraint = DB::table('information_schema.table_constraints as tc')
                    ->join('information_schema.key_column_usage as kcu', static function ($join): void {
                        $join->on('tc.constraint_name', '=', 'kcu.constraint_name')->on(
                            'tc.constraint_schema',
                            '=',
                            'kcu.constraint_schema',
                        );
                    })
                    ->select('tc.constraint_name')
                    ->where('tc.constraint_type', 'FOREIGN KEY')
                    ->where('tc.table_name', $table)
                    ->where('kcu.column_name', $column)
                    ->first();
            }

            if ($constraint) {
                Schema::table($table, static fn (Blueprint $table) => $table->dropForeign([$column]));
            }
        });

        if (app()->runningUnitTests()) {
            UploadedFile::macro(
                'fromFile',
                // @mago-ignore lint:prefer-static-closure
                function (string $path, ?string $name = null): UploadedFile {
                    return UploadedFile::fake()->createWithContent($name ?? basename($path), File::get($path));
                },
            );

            TestResponse::macro('log', function (string $file = 'test-response.json'): TestResponse {
                /** @var TestResponse $this */
                File::put(storage_path('logs/' . $file), $this->getContent());

                return $this;
            });
        }
    }
}
