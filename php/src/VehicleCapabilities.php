<?php
declare(strict_types=1);
namespace CheryVehicleSDK;

/** Permission presentation is separate from equipment support and server execution. */
final class VehicleCapabilities {
    public static function cheryFeatures(array $vehicle,mixed $permissions=null):array {return CheryFeatures::profile($vehicle,$permissions);}
    public static function stspControls(mixed $permissions=null):array {
        $mapping=['rapid_cool'=>null,'rapid_heat'=>null,'air_clean'=>null,'high_temperature_sterilize'=>null,'green_cabin'=>null,'pet_mode'=>null,'sentinel_mode'=>null,'defense_mode'=>null,'camping_mode'=>null,'vehicle_power'=>null,'phev_power'=>null,'air_purifier'=>null,'charging_flap'=>null,'charging_port_lock'=>'00764','nap_mode'=>null,'battery_preheat'=>null,'charge_limit'=>'00784','charge_schedule'=>'00720','travel_schedule'=>'00810','welcome_light'=>null,'low_beam'=>null,'vehicle_inspection'=>null,'cab_overheat'=>null,'remote_start'=>'00779','power_doors'=>null,'scene_control'=>null,'front_defrosting'=>'00657','lock'=>'00623','engine'=>'00779','air'=>'1010','window'=>'00715','tailgate'=>'00717','find_car'=>'00625','sunroof'=>'00714','charge_start_stop_control'=>'00749','steering_wheel_control'=>'00718','seat'=>'00719'];
        $rows=is_array($permissions)?($permissions['funs']??null):null;
        $valid=is_array($rows)&&array_is_list($rows)&&count($rows)>0;$ids=[];
        if($valid){foreach($rows as $row){$code=is_array($row)?($row['cmdCode']??null):null;if(!is_string($code)||!preg_match('/^[A-Za-z0-9]+$/D',$code)||in_array($code,$ids,true)){$valid=false;break;}$ids[]=$code;}}
        $controls=[];foreach($mapping as $action=>$code){$controls[$action]=['sdk_supported'=>true,'service_listed'=>$valid&&$code!==null?in_array($code,$ids,true):null,'account_authorized'=>null,'hardware'=>null,'executable'=>null,'permission_code'=>$code];}
        return ['schema_version'=>1,'platform'=>'2','controls'=>$controls];
    }
    public static function code(mixed $value): ?string {
        if(is_string($value)){$text=preg_replace('/^\s+|\s+$/u','',$value);return is_string($text)&&preg_match('/^[0-9]+$/D',$text)?$text:null;}
        if(is_int($value)){return $value>=0&&$value<=9007199254740991?(string)$value:null;}
        if(is_float($value)&&is_finite($value)&&$value>=0&&$value<=9007199254740991&&floor($value)===$value){return $value==0?'0':sprintf('%.0f',$value);}
        return null;
    }
    public static function zhiyunPermission(array $body,array $path): ?bool {
        if(!array_is_list($path)||count($path)<1||count($path)>8){throw new ZhiyunException('invalid_input');}
        $ids=[];foreach($path as $id){if(!is_string($id)){throw new ZhiyunException('invalid_input');}$id=preg_replace('/^\s+|\s+$/u','',$id);if(!is_string($id)||$id===''){throw new ZhiyunException('invalid_input');}$ids[]=$id;}
        $root=$body['authoriy']??null;if(!is_array($root)||!is_array($root['children']??null)||!array_is_list($root['children'])){return null;}$children=$root['children'];
        foreach($ids as $index=>$id){
            $matches=[];foreach($children as $child){if(is_array($child)&&self::code($child['id']??null)===$id){$matches[]=$child;}}
            if(count($matches)!==1){return null;}$node=$matches[0];$state=self::code($node['state']??null);
            if($state==='0'){return false;}if($state!=='1'){return null;}if($index===count($ids)-1){return true;}
            if(!is_array($node['children']??null)||!array_is_list($node['children'])){return null;}$children=$node['children'];
        }
        return null;
    }
    public static function cheryPermissionListed(mixed $body,string $id): ?bool {
        $target=self::code($id);if($target===null){throw new ZhiyunException('invalid_input');}
        if(!is_array($body)||!array_is_list($body)||count($body)===0){return null;}
        $matches=0;$valid=true;
        foreach($body as $row){if(!is_array($row)){$valid=false;continue;}$code=self::code($row['id']??null);if($code===null){$valid=false;continue;}if($code===$target){$matches++;}}
        if($matches===1){return true;}if($matches>1||!$valid){return null;}return false;
    }
    public static function profile(array $vehicle,string $protocol,mixed $permissions=null): array {
        if(!in_array($protocol,['chery','zhiyun0300'],true)){throw new ZhiyunException('invalid_input');}
        $field=$protocol==='chery'?'powerType':'engineType';$types=['2'=>'hybrid','3'=>'fuel'];if($protocol==='zhiyun0300'){$types['1']='electric';}
        $code=self::code($vehicle[$field]??null);$kind=$code!==null?($types[$code]??'unknown'):'unknown';$supports=is_bool($vehicle['supportControl']??null)?$vehicle['supportControl']:null;
        $trunk=$listed=$open=$close=null;
        $trip=$tripManagement=$tripSettings=null;
        if($protocol==='zhiyun0300'){$body=is_array($permissions)?$permissions:[];$trunk=self::zhiyunPermission($body,['2','205','20502']);$listed=self::zhiyunPermission($body,['2','207']);$open=self::zhiyunPermission($body,['2','207','20701']);$close=self::zhiyunPermission($body,['2','207','20702']);}
        elseif(self::code($vehicle['platform']??null)==='2'){$listed=self::stspControls($permissions)['controls']['tailgate']['service_listed'];}
        else{
            $a=self::cheryPermissionListed($permissions,'207');$b=self::cheryPermissionListed($permissions,'00717');
            if($a===true||$b===true){$listed=true;}elseif($a===false&&$b===false){$listed=false;}
            $legacy=self::code($vehicle['platform']??null)==='0'||$a===true;
            $leaf=function(string $id) use($permissions,$legacy):?bool {$value=self::cheryPermissionListed($permissions,$id);return ($value===true||($value===false&&$legacy))?$value:null;};
            $trunk=$leaf('20502');$open=$leaf('20701');$close=$leaf('20702');
            $trip=$leaf('105');$tripManagement=$leaf('40301');$tripSettings=$leaf('40704');
        }
        return ['schema_version'=>1,'protocol'=>$protocol,'powertrain'=>$kind,'powertrain_field'=>$field,'powertrain_code'=>$code,'supports_remote_control'=>$supports,'trunk_unlock_authorized'=>$trunk,'electric_tailgate_control_listed'=>$listed,'electric_tailgate_open_authorized'=>$open,'electric_tailgate_close_authorized'=>$close,'electric_tailgate_hardware'=>null,'trip_view_authorized'=>$trip,'trip_management_authorized'=>$tripManagement,'trip_settings_authorized'=>$tripSettings];
    }
}
