<?php
declare(strict_types=1);
foreach (['Errors', 'Crypto', 'STSP', 'STSPFeatures', 'QQ', 'VehicleEnergy', 'Models', 'Stores', 'Http', 'ControlCatalog', 'Controls', 'DTSP', 'Client', 'ZhiyunClient', 'ZhiyunResponses', 'VehicleCapabilities', 'CheryFeatures', 'VehicleHealth', 'SliderSession', 'CaptchaSolver', 'JetourStspClient'] as $file) {
    require_once __DIR__ . '/src/' . $file . '.php';
}
