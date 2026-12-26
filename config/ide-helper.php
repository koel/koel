<?php

return [
    /*
     |--------------------------------------------------------------------------
     | Filename & Format
     |--------------------------------------------------------------------------
     |
     | The default filename (without extension) and the format (php or json)
     |
     */

    'filename' => '_ide_helper',
    'format' => 'php',

    /*
     |--------------------------------------------------------------------------
     | Helper files to include
     |--------------------------------------------------------------------------
     |
     | Include helper files. By default not included, but can be toggled with the
     | -- helpers (-H) option. Extra helper files can be included.
     |
     */

    'include_helpers' => false,

    'helper_files' => [
        base_path() . '/vendor/laravel/framework/src/Illuminate/Support/Helpers.php',
    ],

    /*
     |--------------------------------------------------------------------------
     | Model locations to include
     |--------------------------------------------------------------------------
     |
     | Define in which directories the ide-helper:models command should look
     | for models.
     |
     */

    'model_locations' => [
        'app',
    ],

    /*
     |--------------------------------------------------------------------------
     | Extra classes
     |--------------------------------------------------------------------------
     |
     | These implementations are not really extended, but called with magic functions
     |
     */

    'extra' => [
        'Eloquent' => [\Illuminate\Database\Eloquent\Builder::class, \Illuminate\Database\Query\Builder::class],
        'Session' => [\Illuminate\Session\Store::class],
    ],

    'magic' => [
        'Log' => [
            'debug' => \Monolog\Logger::class . '::addDebug',
            'info' => \Monolog\Logger::class . '::addInfo',
            'notice' => \Monolog\Logger::class . '::addNotice',
            'warning' => \Monolog\Logger::class . '::addWarning',
            'error' => \Monolog\Logger::class . '::addError',
            'critical' => \Monolog\Logger::class . '::addCritical',
            'alert' => \Monolog\Logger::class . '::addAlert',
            'emergency' => \Monolog\Logger::class . '::addEmergency',
        ],
    ],

    /*
     |--------------------------------------------------------------------------
     | Interface implementations
     |--------------------------------------------------------------------------
     |
     | These interfaces will be replaced with the implementing class. Some interfaces
     | are detected by the helpers, others can be listed below.
     |
     */

    'interfaces' => [],

    /*
     |--------------------------------------------------------------------------
     | Support for custom DB types
     |--------------------------------------------------------------------------
     |
     | This setting allow you to map any custom database type (that you may have
     | created using CREATE TYPE statement or imported using database plugin
     | / extension to a Doctrine type.
     |
     | Each key in this array is a name of the Doctrine2 DBAL Platform. Currently valid names are:
     | 'postgresql', 'db2', 'drizzle', 'mysql', 'oracle', 'sqlanywhere', 'sqlite', 'mssql'
     |
     | This name is returned by getName() method of the specific Doctrine/DBAL/Platforms/AbstractPlatform descendant
     |
     | The value of the array is an array of type mappings. Key is the name of the custom type,
     | (for example, "jsonb" from Postgres 9.4) and the value is the name of the corresponding Doctrine2 type (in
     | our case it is 'json_array'. Doctrine types are listed here:
     | http://doctrine-dbal.readthedocs.org/en/latest/reference/types.html
     |
     | So to support jsonb in your models when working with Postgres, just add the following entry to the array below:
     |
     | "postgresql" => array(
     |       "jsonb" => "json_array",
     |  ),
     |
     */
    'custom_db_types' => [],
];
