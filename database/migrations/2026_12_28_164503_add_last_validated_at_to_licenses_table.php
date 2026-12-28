<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::table('licenses', static function (Blueprint $table): void {
            $table->timestamp('last_validated_at')->nullable();
        });
    }
};
