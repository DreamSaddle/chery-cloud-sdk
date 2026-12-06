<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
final class ZhiyunResponses {
    private static function flag(mixed $v):string {if(is_string($v)){return trim($v);}if((is_int($v)||is_float($v))&&($v==0||$v==1)){return (string)(int)$v;}return '';}
    public static function state(array $raw):array {
        $time=$raw['time']??null;
        return ['schema_version'=>1,'protocol'=>'zhiyun0300','data_time'=>is_string($time)&&trim($time)!==''?$time:null,
            'online'=>['0'=>false,'1'=>true][self::flag($raw['online']??null)]??null,
            'door_lock'=>['0'=>'locked','1'=>'unlocked'][self::flag($raw['doorLock']??null)]??'unknown',
            'engine'=>['0'=>'off','1'=>'on'][self::flag($raw['engineState']??null)]??'unknown',
            'air'=>['0'=>'off','1'=>'on'][self::flag($raw['airState']??null)]??'unknown',
            'odometer'=>VehicleEnergy::number($raw['odometer']??null,false),
            'fuel_percent'=>VehicleEnergy::number($raw['oilSurplus']??null,true),
            'remaining_range'=>VehicleEnergy::number($raw['mileageSurplus']??null,false)]+VehicleEnergy::fromState($raw)->toArray();
    }
    public static function receipt(array $r):array {
        $status=['succeeded'=>'success','failed'=>'failed','pending'=>'pending','requires_vehicle_confirmation'=>'requires_vehicle_confirmation'][$r['status']??'']??'pending';
        $state=self::state($r['state']);
        return ['schema_version'=>1,'protocol'=>'zhiyun0300','status'=>$status,'result_code'=>$r['result'],'message'=>$r['message'],'data_time'=>$state['data_time'],'succeeded'=>$status==='success','requires_vehicle_confirmation'=>$status==='requires_vehicle_confirmation','vehicle_state'=>$state];
    }
    public static function error(ZhiyunException $e):array{return ['schema_version'=>1,'protocol'=>'zhiyun0300','status'=>'error','error_kind'=>$e->kind,'code'=>$e->businessCode,'message'=>$e->serverMessage,'automatic_retry'=>false];}
}
