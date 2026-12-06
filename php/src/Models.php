<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
final class CommandTicket {
    public function __construct(public readonly string $vin, public readonly string $seq, public readonly string $action, public readonly bool $accepted = true, public readonly int $platform = 0) {}
    public function __debugInfo(): array { return ['action'=>$this->action, 'accepted'=>$this->accepted, 'vin_suffix'=>substr($this->vin,-4)]; }
}
final class CommandResult implements \JsonSerializable {
    public function __construct(public readonly string $status, public readonly string $resultCode = '', public readonly string $resultTime = '', public readonly array $reasons = [], public readonly string $message = '') {}
    public function succeeded(): bool { return $this->status === 'success'; }
    public function jsonSerialize(): array { return ['status'=>$this->status,'result_code'=>$this->resultCode,'result_time'=>$this->resultTime,'reasons'=>$this->reasons,'message'=>$this->message]; }
}
final class VehicleState implements \JsonSerializable {
    public readonly float $fetchedAt;
    public function __construct(public readonly array $values) { $this->fetchedAt = microtime(true); }
    public function dataTime(): ?string { return $this->values['time'] ?? null; }
    public function toArray(bool $includeLocation = false): array {
        $out = $this->values; unset($out['vin']);
        if (!$includeLocation) { unset($out['lat'], $out['lon']); }
        return $out;
    }
    public function energy(): VehicleEnergy { return VehicleEnergy::fromState($this->values); }
    public function summary(): array {
        $v=$this->values;
        return ['data_time'=>$this->dataTime(), 'door_lock'=>['0'=>'locked','1'=>'unlocked'][(string)($v['doorLock']??'')]??'unknown',
            'engine'=>['0'=>'off','1'=>'on'][(string)($v['engineState']??'')]??'unknown',
            'air'=>['0'=>'on','1'=>'off'][(string)($v['airState']??'')]??'unknown',
            'odometer'=>$v['odometer']??null,'fuel_percent'=>$v['oilSurplus']??null,'remaining_range'=>$v['mileageSurplus']??null]+$this->energy()->toArray();
    }
    public function jsonSerialize(): array { return $this->toArray(); }
}
