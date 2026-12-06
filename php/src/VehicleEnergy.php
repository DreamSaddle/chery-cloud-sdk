<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
final class VehicleEnergy implements \JsonSerializable {
    public function __construct(public readonly ?float $batteryPercent, public readonly ?float $electricRange) {}
    public static function number(mixed $value, bool $percent): ?float {
        if(is_string($value)){$value=trim($value);if(!preg_match('/^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)$/D',$value)){return null;}}
        elseif(!is_int($value)&&!is_float($value)){return null;}
        $n=(float)$value;if(!is_finite($n)||$n<0||($percent&&$n>100)){return null;}return $n;
    }
    public static function fromState(array $value):self{return new self(self::number($value['electricitySurplus']??null,true),self::number($value['electricitymileage']??null,false));}
    public function toArray():array{return ['battery_percent'=>$this->batteryPercent,'electric_range'=>$this->electricRange];}
    public function jsonSerialize():array{return $this->toArray();}
}
