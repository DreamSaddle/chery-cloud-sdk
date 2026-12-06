<?php
declare(strict_types=1);
namespace CheryVehicleSDK;
/** STSP wire primitives and limited control mapping. */
final class STSP {
    public static function defaults(): array { return json_decode(file_get_contents(__DIR__.'/stsp_defaults.json'),true,512,JSON_THROW_ON_ERROR); }
    public static function decodeBody(string $value): string {
        $value=str_replace(["\r","\n","\t"," "],'',$value);
        if($value===''||strlen($value)%4!==0||!preg_match('/^[A-Za-z0-9+\/]*={0,2}$/D',$value)){throw new ProtocolException('Invalid STSP response body encoding');}
        $raw=base64_decode($value,true);if($raw===false||base64_encode($raw)!==$value){throw new ProtocolException('Invalid STSP response body encoding');}return $raw;
    }
    public static function publicKey(array $config): \OpenSSLAsymmetricKey {
        $raw=base64_decode($config['public_key_base64'],true);if($raw===false){throw new ProtocolException('Invalid STSP public key');}
        $key=openssl_pkey_get_public("-----BEGIN PUBLIC KEY-----\n".chunk_split(base64_encode($raw),64,"\n")."-----END PUBLIC KEY-----\n");
        if($key===false||openssl_pkey_get_details($key)['bits']!==2048){throw new ProtocolException('STSP RSA2048 public key required');}return $key;
    }
    public static function rsaEncrypt(string $plain,\OpenSSLAsymmetricKey $key): string {
        if(strlen($plain)>245){throw new ProtocolException('STSP RSA request exceeds 245 bytes');}
        if(!openssl_public_encrypt($plain,$cipher,$key,OPENSSL_PKCS1_PADDING)){throw new ProtocolException('STSP RSA encryption failed');}return $cipher;
    }
    public static function rsaRecover(string $raw,\OpenSSLAsymmetricKey $key): string {
        if($raw===''||strlen($raw)%256!==0){throw new ProtocolException('Invalid STSP RSA response');}$out='';
        foreach(str_split($raw,256) as $block){if(!openssl_public_decrypt($block,$plain,$key,OPENSSL_PKCS1_PADDING)){throw new ProtocolException('Invalid STSP RSA response padding');}$out.=$plain;}return $out;
    }
    public static function aes(string $data,string $key,bool $decrypt=false): string {
        if(strlen($key)!==16){throw new ProtocolException('Invalid STSP AES key');}
        if($decrypt&&($data===''||strlen($data)%16!==0)){throw new ProtocolException('Invalid STSP AES response');}
        $out=$decrypt?openssl_decrypt($data,'aes-128-ecb',$key,OPENSSL_RAW_DATA):openssl_encrypt($data,'aes-128-ecb',$key,OPENSSL_RAW_DATA);
        if($out===false){throw new ProtocolException('STSP AES operation failed');}return $out;
    }
    public static function sign(array $fields,string $secret): string {
        ksort($fields,SORT_STRING);$plain='';foreach($fields as $key=>$value){$plain.=$key.'='.trim((string)$value).'&';}
        return strtoupper(base64_encode(hash('sha256',$plain.'secretKey='.$secret,true)));
    }
    public static function state(array $body): array {
        foreach(['latitude'=>'lat','longitude'=>'lon'] as $from=>$to){if(array_key_exists($from,$body)){$body[$to]=$body[$from];unset($body[$from]);}}
        foreach(['soc'=>'electricitySurplus','electricEnduranceMileage'=>'electricitymileage'] as $from=>$to){if(array_key_exists($from,$body)){$body[$to]=$body[$from];}}
        foreach(['doorLock'=>['1'=>'0','2'=>'1'],'trunkDoor'=>['2'=>'0','1'=>'1']] as $field=>$mapping){if(array_key_exists($field,$body)){$raw=$body[$field];$body['stspRaw'.ucfirst($field)]=$raw;$body[$field]=$mapping[(string)$raw]??'0xFFFF';}}return $body;
    }
    public static function command(string $action,array $params): array {
        if($action==='air'&&array_key_exists('frontDefrosting',$params)){if(count($params)!==1){throw new SdkException('STSP defrost must be independent');}$value=$params['frontDefrosting'];if(!in_array($value,['0','1'],true)){throw new SdkException('Invalid defrost state');}return ['code'=>'DEFROSTING','value'=>$value==='0'?2:1];}

        if($action==='find_car'){
            if(array_diff(array_keys($params),['controlType'])){throw new SdkException('Unsupported STSP parameters');}
            $mode=$params['controlType']??null;if(!is_int($mode)){throw new SdkException('Invalid STSP mode');}
            $values=['1'=>0,'2'=>1,'3'=>2];if(!array_key_exists($mode,$values)){throw new SdkException('Invalid STSP mode');}$command=['code'=>'FindCar','value'=>$values[$mode]];
            return $command;
        }
        if($action==='sunroof'){
            if(array_diff(array_keys($params),['controlType', 'skylightType'])||($params['skylightType']??null)!=='0'){throw new SdkException('Unsupported STSP parameters');}
            $mode=$params['controlType']??null;if(!is_string($mode)){throw new SdkException('Invalid STSP mode');}
            $values=['0'=>1,'1'=>0,'2'=>3];if(!array_key_exists($mode,$values)){throw new SdkException('Invalid STSP mode');}$command=['code'=>'SkyWindow','value'=>$values[$mode]];
            return $command;
        }
        if($action==='charge_start_stop_control'){
            if(array_diff(array_keys($params),['controlType'])){throw new SdkException('Unsupported STSP parameters');}
            $mode=$params['controlType']??null;if(!is_string($mode)){throw new SdkException('Invalid STSP mode');}
            $values=['0'=>0,'1'=>2];if(!array_key_exists($mode,$values)){throw new SdkException('Invalid STSP mode');}$command=['code'=>'CHARGE_TYPE','value'=>$values[$mode]];
            return $command;
        }
        if($action==='steering_wheel_control'){
            if(array_diff(array_keys($params),['controlType', 'level'])){throw new SdkException('Unsupported STSP parameters');}
            $mode=$params['controlType']??null;if(!is_string($mode)){throw new SdkException('Invalid STSP mode');}
            $values=['0'=>2,'1'=>1];if(!array_key_exists($mode,$values)){throw new SdkException('Invalid STSP mode');}$command=['code'=>'STEERING_WHEEL_HEATING','value'=>$values[$mode]];
            $level=$params['level']??0;if(!is_int($level)||$level<0||$level>2147483647){throw new SdkException('Invalid heating level');}$command['extCmd']=[['code'=>'STEERING_WHEEL_HEATING_TEMPT','value'=>0],['code'=>'HEATING_GEAR_TEMPT','value'=>$level]];
            return $command;
        }
        if($action==='seat'){return self::seatCommand($params);}
        if(in_array($action,['lock','unlock'],true)){$value=$action==='lock'?'0':'1';if(($params['lockType']??null)!==$value){throw new SdkException('STSP lockType mismatch');}return ['code'=>'Fortification','value'=>$value];}
        if(in_array($action,['engine_start','engine_stop','engine','tailgate_open','tailgate_close','tailgate'],true)){$state=$params['controlType']??null;if(!in_array($state,['0','1'],true)){throw new SdkException('Unsupported STSP controlType');}return ['code'=>str_starts_with($action,'engine')?'StartVehicle':'TRUNK_DOOR','value'=>$state==='1'?1:2];}
        if($action==='back_lock_control'){return ['code'=>'TRUNK_DOOR','value'=>1];}
        if(in_array($action,['window_close','window_vent','window_open','window'],true)){
            foreach($params as $field=>$value){if($field!=='controlType'&&$value!==null&&$value!==''){throw new SdkException('Individual STSP windows require experimental command');}}
            $state=$params['controlType']??null;if($state==='0'||$state==='2'){return ['code'=>'WINDOW_ALL','value'=>$state==='0'?2:1];}
            if($state!=='1'){throw new SdkException('Unsupported STSP window action');}$ext=[];foreach(['leftBackWindow','rightBackWindow','leftFrontWindow','rightFrontWindow'] as $code){$ext[]=['code'=>$code,'value'=>2];}return ['code'=>'WinSkylight','extCmd'=>$ext];
        }
        if($action!=='air'){throw new SdkException('Unsupported STSP typed action; use explicit experimental command if required');}
        foreach($params as $key=>$value){if(!in_array($key,['airType','airControlType','temperature','times'],true)&&$value!==null&&$value!==''){throw new SdkException('Unsupported STSP air parameter');}}
        if(($params['airType']??null)!=='0'||!in_array($params['airControlType']??null,['0','1'],true)){throw new SdkException('Unsupported STSP air action');}
        $command=['code'=>'AutoAirConditioner','value'=>(int)$params['airControlType']];
        if($params['airControlType']==='1'){$temperature=$params['temperature']??null;if(!is_numeric($temperature)||!is_finite((float)$temperature)||(float)$temperature<16||(float)$temperature>32){throw new SdkException('STSP air temperature must be between 16 and 32');}$temperature=(float)$temperature;$command['extCmd']=[['code'=>'mainAcTemperature','value'=>$temperature],['code'=>'viceAcTemperature','value'=>$temperature]];}return $command;
    }
    public static function result(array $value,CommandTicket $ticket): CommandResult {
        if($ticket->seq===''||($value['sendId']??null)!==$ticket->seq||(isset($value['vin'])&&$value['vin']!==$ticket->vin)){return new CommandResult('pending');}
        $status=(string)($value['status']??'');$reason=(string)($value['failedReason']??'');$state=in_array($status,['CMD_SUCCEED','CMD_START_SUCCEED'],true)?'success':($status==='CMD_PROCESSING'?'pending':'failed');return new CommandResult($state,$status,'',$reason!==''?[$reason]:[],$reason);
    }

    /** Validates one experimental command; this is not a declaration of vehicle support. */
    public static function validateCommand(array $command): array {
        $nodes=0;$visit=function(array $node,int $depth)use(&$visit,&$nodes):void{
            $nodes++;if($depth>8||$nodes>128||array_is_list($node)){throw new SdkException('STSP command object exceeds bounds');}
            $code=$node['code']??null;if(!is_string($code)||!QQ::safe($code)||strlen($code)>128){throw new SdkException('STSP command code required');}
            foreach($node as $field=>$value){if(!is_string($field)||!preg_match('/^[A-Za-z][A-Za-z0-9_]{0,63}$/D',$field)||in_array($field,['userId','vin','path','modelCode','pcode','apiCode'],true)){throw new SdkException('Invalid STSP command field');}
                if($field==='code'){continue;}if($field==='extCmd'){if(!is_array($value)||!array_is_list($value)||count($value)>32){throw new SdkException('STSP extCmd must be bounded object array');}foreach($value as $child){if(!is_array($child)){throw new SdkException('STSP extCmd object required');}$visit($child,$depth+1);}continue;}
                if(($value!==null&&!is_scalar($value))||(is_float($value)&&!is_finite($value))){throw new SdkException('STSP command value must be JSON scalar');}
            }
        };$visit($command,1);try{$wire=Crypto::json($command);}catch(\JsonException){throw new SdkException('Invalid STSP command JSON');}if(strlen($wire)>65536){throw new SdkException('STSP command exceeds JSON size limit');}return json_decode($wire,true,512,JSON_THROW_ON_ERROR);
    }

    public static function seatGrade(mixed $value,int $max):int {if(!is_string($value)&&!is_int($value)){throw new SdkException('Seat grade must be canonical integer');}$s=(string)$value;if(!preg_match('/^(0|[1-9][0-9]*)$/D',$s)||(string)(int)$s!==$s||(int)$s>$max){throw new SdkException('Seat grade outside supported range');}return (int)$s;}
    private static function seatCommand(array $params):array {
        $heat=['mSeatHeating'=>'LEFTHEAT','pSeatHeating'=>'RIGHTHEAT','blSeatHeating'=>'BACKLEFTHEAT','bmSeatHeating'=>'BACKMIDDLEHEAT','brSeatHeating'=>'BACKRIGHTHEAT'];$vent=['mSeatAiry'=>'LEFTBLOW','pSeatAiry'=>'RIGHTBLOW'];$hasHeat=false;$hasVent=false;
        foreach($params as $field=>$value){if(isset($heat[$field])){$hasHeat=true;}elseif(isset($vent[$field])){$hasVent=true;}else{throw new SdkException('STSP seat field or duration unsupported');}self::seatGrade($value,3);}
        if(!$hasHeat&&!$hasVent){throw new SdkException('STSP seat requires intent');}if($hasHeat&&$hasVent){throw new SdkException('STSP heating and ventilation must be separate commands');}
        $mapping=$hasHeat?$heat:$vent;$code=$hasHeat?'SEAT_HEATING':'SEAT_VEN';$ext=[];$zeros=0;foreach($mapping as $field=>$target){if(array_key_exists($field,$params)){$grade=self::seatGrade($params[$field],3);if($grade===0){$zeros++;$grade=8;}$ext[]=['code'=>$target,'value'=>$grade];}}
        if($hasHeat&&$zeros===5){return ['code'=>$code,'value'=>2];}return ['code'=>$code,'value'=>1,'extCmd'=>$ext];
    }

}
