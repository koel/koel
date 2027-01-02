<?php

declare(strict_types=1);

use Rector\CodeQuality\Rector\If_\ArrayExplicitBoolCompareRector;
use Rector\CodeQuality\Rector\If_\ExplicitNullableObjectInstanceRector;
use Rector\CodingStyle\Rector\ClassMethod\MakeInheritedMethodVisibilitySameAsParentRector;
use Rector\Config\RectorConfig;
use Rector\Php81\Rector\Array_\ArrayToFirstClassCallableRector;
use Rector\PHPUnit\CodeQuality\Rector\Class_\PreferPHPUnitThisCallRector;
use Rector\PHPUnit\CodeQuality\Rector\ClassMethod\AddInstanceofAssertForNullableArgumentRector;
use Rector\PHPUnit\CodeQuality\Rector\ClassMethod\AddInstanceofAssertForNullableInstanceRector;
use Rector\Privatization\Rector\Class_\FinalizeTestCaseClassRector;
use Rector\TypeDeclaration\Rector\ClassMethod\ReturnTypeFromReturnDirectArrayRector;
use Rector\TypeDeclaration\Rector\ClassMethod\ReturnTypeFromReturnNewRector;
use Rector\TypeDeclaration\Rector\ClassMethod\ReturnTypeFromStrictTypedCallRector;
use Rector\TypeDeclaration\Rector\ClassMethod\ReturnUnionTypeRector;
use Rector\TypeDeclaration\Rector\StmtsAwareInterface\SafeDeclareStrictTypesRector;
use Rector\TypeDeclarationDocblocks\Rector\ClassMethod\AddParamArrayDocblockFromDimFetchAccessRector;

return RectorConfig::configure()
    ->withPaths([
        __DIR__ . '/app',
        __DIR__ . '/bootstrap',
        __DIR__ . '/config',
        __DIR__ . '/database/factories',
        __DIR__ . '/database/seeders',
        __DIR__ . '/routes',
        __DIR__ . '/tests',
    ])
    ->withPhpSets()
    ->withPreparedSets(
        deadCode: true,
        codeQuality: true,
        codingStyle: true,
        typeDeclarations: true,
        privatization: true,
        phpunitCodeQuality: true,
    )
    ->withRules([
        AddParamArrayDocblockFromDimFetchAccessRector::class,
    ])
    ->withSkip([
        __DIR__ . '/bootstrap/cache',

        // project conventions
        AddInstanceofAssertForNullableArgumentRector::class,
        AddInstanceofAssertForNullableInstanceRector::class,
        ArrayExplicitBoolCompareRector::class,
        ExplicitNullableObjectInstanceRector::class,
        FinalizeTestCaseClassRector::class,
        MakeInheritedMethodVisibilitySameAsParentRector::class,
        PreferPHPUnitThisCallRector::class,
        SafeDeclareStrictTypesRector::class,

        // closures cannot be stored by "artisan config:cache"
        ArrayToFirstClassCallableRector::class => [__DIR__ . '/config'],

        // controllers have no return types
        ReturnTypeFromReturnDirectArrayRector::class => [__DIR__ . '/app/Http/Controllers'],
        ReturnTypeFromReturnNewRector::class => [__DIR__ . '/app/Http/Controllers'],
        ReturnTypeFromStrictTypedCallRector::class => [__DIR__ . '/app/Http/Controllers'],
        ReturnUnionTypeRector::class => [__DIR__ . '/app/Http/Controllers'],
    ]);
