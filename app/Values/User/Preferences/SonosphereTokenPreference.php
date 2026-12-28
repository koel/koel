<?php

namespace App\Values\User\Preferences;

class SonosphereTokenPreference extends Preference
{
    public function isCustomizable(): bool
    {
        return false;
    }

    public function isEncrypted(): bool
    {
        return true;
    }
}
