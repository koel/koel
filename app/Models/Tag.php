<?php

namespace App\Models;

use Carbon\Carbon;
use Database\Factories\TagFactory;
use Illuminate\Database\Eloquent\Attributes\Fillable;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Database\Eloquent\Concerns\HasUlids;
use Illuminate\Database\Eloquent\Factories\HasFactory;
use Illuminate\Database\Eloquent\Model;
use Illuminate\Database\Eloquent\Relations\BelongsTo;
use Illuminate\Database\Eloquent\Relations\BelongsToMany;

/**
 * @property Carbon $created_at
 * @property Collection<array-key, Album> $albums
 * @property Collection<array-key, Artist> $artists
 * @property Collection<array-key, Podcast> $podcasts
 * @property Collection<array-key, RadioStation> $radioStations
 * @property Collection<array-key, Song> $songs
 * @property User $user
 * @property int $user_id
 * @property string $id
 * @property string $name
 *
 * @method static TagFactory factory(...$parameters)
 */
#[Fillable(['name'])]
class Tag extends Model
{
    use HasFactory;
    use HasUlids;

    public function user(): BelongsTo
    {
        return $this->belongsTo(User::class);
    }

    public function songs(): BelongsToMany
    {
        return $this->belongsToMany(Song::class);
    }

    public function albums(): BelongsToMany
    {
        return $this->belongsToMany(Album::class);
    }

    public function artists(): BelongsToMany
    {
        return $this->belongsToMany(Artist::class);
    }

    public function podcasts(): BelongsToMany
    {
        return $this->belongsToMany(Podcast::class);
    }

    public function radioStations(): BelongsToMany
    {
        return $this->belongsToMany(RadioStation::class);
    }

    public function ownedBy(User $user): bool
    {
        return $this->user_id === $user->id;
    }
}
