<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
class SdkException extends \RuntimeException {}
class BusinessException extends SdkException {
    public function __construct(public readonly string $businessCode, public readonly string $operation, public readonly string $serverMessage = '') {
        parent::__construct($operation . ': business code ' . $businessCode);
    }
}
class HttpException extends SdkException {
    public function __construct(public readonly int $httpStatus) { parent::__construct('HTTP status ' . $httpStatus); }
}
class TransportException extends SdkException {}
class ProtocolException extends SdkException {}
class CommandUncertainException extends SdkException {
    public function __construct(public readonly CommandTicket $ticket) {
        parent::__construct('Command delivery uncertain; query original ticket instead of automatically resubmitting');
    }
}
class CommandTimeoutException extends SdkException {
    public function __construct(public readonly CommandTicket $ticket) {
        parent::__construct('No matching final receipt before deadline; physical state unknown');
    }
}
