<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::table('playlists', static function (Blueprint $table): void {
            $table->unsignedInteger('smart_limit')->nullable();
            $table->string('smart_limit_unit', 16)->nullable();
            $table->string('smart_order', 32)->nullable();
        });
    }
};
