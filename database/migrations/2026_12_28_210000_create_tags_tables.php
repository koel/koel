<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('tags', static function (Blueprint $table): void {
            $table->string('id', 26)->primary();
            $table->unsignedInteger('user_id');
            $table->string('name');
            $table->timestamps();

            $table->unique(['user_id', 'name']);
            $table->foreign('user_id')->references('id')->on('users')->cascadeOnUpdate()->cascadeOnDelete();
        });

        foreach (['song' => 36, 'album' => 26, 'artist' => 26] as $taggable => $keyLength) {
            Schema::create("{$taggable}_tag", static function (Blueprint $table) use ($taggable, $keyLength): void {
                $table->string('tag_id', 26);
                $table->string("{$taggable}_id", $keyLength);

                $table->primary(['tag_id', "{$taggable}_id"]);
                $table->index("{$taggable}_id");

                $table->foreign('tag_id')->references('id')->on('tags')->cascadeOnUpdate()->cascadeOnDelete();
                $table
                    ->foreign("{$taggable}_id")
                    ->references('id')
                    ->on(str($taggable)->plural()->toString())
                    ->cascadeOnUpdate()
                    ->cascadeOnDelete();
            });
        }
    }
};
