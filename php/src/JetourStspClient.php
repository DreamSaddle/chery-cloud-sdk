<?php
declare(strict_types=1);
namespace CheryVehicleSDK;

/** Independent read-only adapter; supplied token and stable device ID, no login, SMS or controls. */
final class JetourStspClient {
    private const AUTH='/app-vehicle/v1/appKey/sdkAuth';
    private const VEHICLES='/app-btkey/v1/btKey/queryBindList';
    private const STATE='/app-vehicle/v2/appVehicle/queryVehStatusEV';
    private const PERMISSIONS='/app-vehicle/v1/appVehicle/getVehFuns';
    private Transport $http;
    private array $config;
    private \OpenSSLAsymmetricKey $publicKey;
    private ?string $key=null;
    private string $userId='';
    private bool $busy=false;
    public function __construct(private string $sdkToken,private string $deviceId,?Transport $transport=null,private float $timeout=20,?array $config=null) {
        self::credential($sdkToken,8192);self::credential($deviceId,128);
        if(!is_finite($timeout)||$timeout<=0){throw new SdkException('Invalid Jetour timeout');}
        $this->config=$config??STSP::defaults();
        foreach(['base_url','app_id','app_secret','public_key_base64'] as $field){if(!is_string($this->config[$field]??null)){throw new SdkException('Invalid Jetour configuration');}}
        $url=parse_url($this->config['base_url']);
        if($url===false||($url['scheme']??null)!=='https'||empty($url['host'])||isset($url['user'])||isset($url['pass'])||isset($url['query'])||isset($url['fragment'])||!in_array($url['path']??'',['','/'],true)){throw new SdkException('HTTPS Jetour base required');}
        self::credential($this->config['app_id'],256);self::credential($this->config['app_secret'],4096);
        $this->publicKey=STSP::publicKey($this->config);$this->http=$transport??new CurlTransport();
    }
    public function __debugInfo():array{return ['client'=>'JetourStspClient [redacted]'];}
    private static function credential(string $value,int $max):void {if($value===''||strlen($value)>$max||trim($value)!==$value||preg_match('/[\x00-\x1f\x7f]/',$value)){throw new SdkException('Invalid Jetour credential');}}
    private static function vin(string $vin):void {if(!preg_match('/^[A-HJ-NPR-Z0-9]{17}$/D',$vin)){throw new SdkException('Invalid Jetour VIN');}}
    private function operation(callable $operation):mixed {if($this->busy){throw new SdkException('Jetour operation already in progress');}$this->busy=true;try{return $operation();}finally{$this->busy=false;}}
    public function updateCredentials(string $sdkToken,string $deviceId):void {
        self::credential($sdkToken,8192);self::credential($deviceId,128);
        $this->operation(function()use($sdkToken,$deviceId):void{if($this->sdkToken!==$sdkToken||$this->deviceId!==$deviceId){$this->key=null;$this->userId='';$this->sdkToken=$sdkToken;$this->deviceId=$deviceId;}});
    }
    /** Returns only the SDK-auth user ID; AES material remains private. */
    public function authenticate():string {return $this->operation(function():string{$this->ensureAuth();return $this->userId;});}
    private function ensureAuth():void {
        if($this->key!==null&&$this->userId!==''){return;}
        $value=$this->request(self::AUTH,['userId'=>'','phoneSn'=>md5($this->deviceId),'osType'=>'ANDROID','osVersion'=>'33','deviceToken'=>''],null);
        if(!is_string($value['aesKey']??null)){throw new ProtocolException('Jetour sdkAuth identity is incomplete');}
        $user=self::userId($value['userId']??null);self::credential($value['aesKey'],4096);
        $this->userId=$user;$this->key=substr(md5($value['aesKey']),8,16);
    }
    private function request(string $path,array $body,?string $key):array {
        if(!in_array($path,[self::AUTH,self::VEHICLES,self::STATE,self::PERMISSIONS],true)){throw new SdkException('Unsupported Jetour read route');}
        $plain=Crypto::json($body);$app=$this->config['app_id'];
        $fields=['apiCode'=>$path,'appId'=>$app,'body'=>$plain,'randomstr'=>bin2hex(random_bytes(16)),
            'transationid'=>$app.date('YmdHis').sprintf('%08d',random_int(0,99999999)),'timestamp'=>(string)(int)floor(microtime(true)*1000)];
        $fields['sign']=STSP::sign($fields,$this->config['app_secret']);
        $fields['body']=base64_encode($key===null?STSP::rsaEncrypt($plain,$this->publicKey):STSP::aes($plain,$key));
        $response=$this->http->request('POST',rtrim($this->config['base_url'],'/').$path,
            ['Content-Type'=>'application/json; charset=utf-8','User-Agent'=>'okhttp/4.12.0','Access_token'=>$this->sdkToken,
             'tenantId'=>'jetour','channelCode'=>'jetour','channel_code'=>'jetour','X-BIZ-BRAND'=>'jetour'],Crypto::json($fields),$this->timeout);
        if(!is_int($response['status']??null)||$response['status']<200||$response['status']>=300){throw new HttpException(is_int($response['status']??null)?$response['status']:0);}
        $raw=$response['body']??null;if(!is_string($raw)||strlen($raw)>8*1024*1024){throw new ProtocolException('Invalid Jetour response');}
        try{$env=json_decode($raw,true,512,JSON_THROW_ON_ERROR);}catch(\JsonException){throw new ProtocolException('Jetour response is not JSON');}
        if(!is_array($env)||!str_starts_with(ltrim($raw),'{')){throw new ProtocolException('Jetour response object required');}
        if(($env['status']??null)!=='SUCCEED'||(string)($env['errorCode']??'')!=='200'){
            $message=trim((string)($env['errorMessage']??'').' '.(string)($env['extMessage']??''));
            throw new BusinessException((string)($env['errorCode']??'missing'),$path,$message);
        }
        if(array_key_exists('apiCode',$env)&&!in_array($env['apiCode'],[$path,'/jetour.mychery.com:86'.$path],true)){throw new ProtocolException('Jetour response route mismatch');}
        if(!is_string($env['body']??null)||strlen($env['body'])>1400000){throw new ProtocolException('Invalid Jetour encrypted body');}
        $cipher=STSP::decodeBody($env['body']);if(strlen($cipher)>1024*1024){throw new ProtocolException('Jetour body too large');}
        $clear=$key===null?STSP::rsaRecover($cipher,$this->publicKey):STSP::aes($cipher,$key,true);
        try{$value=json_decode($clear,true,512,JSON_THROW_ON_ERROR);}catch(\JsonException){throw new ProtocolException('Invalid Jetour decrypted JSON');}
        if(!is_array($value)||!str_starts_with(ltrim($clear),'{')){throw new ProtocolException('Jetour decrypted object required');}
        if($key!==null&&array_key_exists('userId',$value)&&self::userId($value['userId'])!==$this->userId){throw new ProtocolException('Jetour response account mismatch');}
        return $value;
    }
    private static function userId(mixed $value):string {
        if(is_int($value)&&$value>=0&&$value<=9007199254740991){return (string)$value;}
        if(is_string($value)){self::credential($value,256);if(!preg_match('/^[\x20-\x7e]+$/D',$value)){throw new ProtocolException('Jetour user ID must be ASCII');}return $value;}
        throw new ProtocolException('Invalid Jetour user ID');
    }
    /** Merges bound/shared rows. Source labels never imply action permissions. */
    public function vehicles():array {return $this->operation(fn():array=>$this->readVehicles());}
    private function readVehicles():array {
        $this->ensureAuth();$raw=$this->request(self::VEHICLES,['brandCode'=>'JETOUR','userId'=>$this->userId],$this->key);
        $result=[];$indexes=[];
        foreach(['bindDtos'=>'bound','grantDtos'=>'granted'] as $field=>$label){
            $rows=$raw[$field]??null;if(!is_array($rows)||!array_is_list($rows)||count($rows)>4096){throw new ProtocolException('Invalid Jetour vehicle list');}
            $seen=[];
            foreach($rows as $row){if(!is_array($row)||!is_string($row['vin']??null)){throw new ProtocolException('Invalid Jetour vehicle row');}$vin=$row['vin'];self::vin($vin);if(isset($seen[$vin])){throw new ProtocolException('Duplicate VIN within Jetour list group');}$seen[$vin]=true;
                if(array_key_exists($vin,$indexes)){$at=$indexes[$vin];if(!in_array($label,$result[$at]['jetourListSources'],true)){$result[$at]['jetourListSources'][]=$label;}
                    continue;}
                if(count($result)>=4096){throw new ProtocolException('Jetour merged list exceeds limit');}
                $row['jetourListSources']=[$label];$indexes[$vin]=count($result);$result[]=$row;
            }
        }
        return $result;
    }
    private function bound(string $vin):void {self::vin($vin);foreach($this->readVehicles() as $row){if($row['vin']===$vin){return;}}throw new SdkException('Vehicle is not in current Jetour account list');}
    public function state(string $vin):array {return $this->operation(function()use($vin):array{
        $this->bound($vin);$raw=$this->request(self::STATE,['userId'=>$this->userId,'vin'=>$vin],$this->key);
        if(($raw['vin']??null)!==$vin){throw new ProtocolException('Jetour state VIN mismatch');}return self::normalizeState($raw);
    });}
    public function permissions(string $vin):array {return $this->operation(function()use($vin):array{
        $this->bound($vin);$raw=$this->request(self::PERMISSIONS,['userId'=>$this->userId,'vin'=>$vin],$this->key);
        if(array_key_exists('vin',$raw)&&$raw['vin']!==$vin){throw new ProtocolException('Jetour permission VIN mismatch');}return $raw;
    });}
    /** Pure aliases: lockParameter must be bool; unlockStatus remains unknown. */
    public static function normalizeState(array $raw):array {
        $out=$raw;if(array_key_exists('doorLock',$raw)){$out['stspRawDoorLock']=$raw['doorLock'];}$out['doorLock']='0xFFFF';
        if(($raw['lockParameter']??null)===true){$out['doorLock']='0';}elseif(($raw['lockParameter']??null)===false){$out['doorLock']='1';}
        foreach(['lfbfDoor'=>'frontLeftDoor','rhbfDoor'=>'frontRightDoor','lrbfDoor'=>'backLeftDoor','rrbfDoor'=>'backRightDoor'] as $source=>$target){
            $out[$target]='0xFFFF';if(array_key_exists($source,$raw)){$value=$raw[$source];$out[$target]=in_array($value,[0,1,0.0,1.0,'0','1'],true)?$value:'0xFFFF';}
        }
        if(array_key_exists('trunkDoor',$raw)){$value=$raw['trunkDoor'];$out['stspRawTrunkDoor']=$value;$out['trunkDoor']=in_array($value,[1,1.0,'1'],true)?'1':(in_array($value,[2,2.0,'2'],true)?'0':'0xFFFF');}
        foreach(['soc'=>'electricitySurplus','electricEnduranceMileage'=>'electricitymileage','latitude'=>'lat','longitude'=>'lon'] as $source=>$target){if(array_key_exists($source,$raw)){$out[$target]=$raw[$source];}if($source==='latitude'||$source==='longitude'){unset($out[$source]);}}return $out;
    }
}
