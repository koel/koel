<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        foreach (['podcast' => 36, 'radio_station' => 26] as $taggable => $keyLength) {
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
