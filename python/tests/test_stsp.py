import base64
import hashlib
import json
import unittest
from unittest.mock import patch
from cryptography.hazmat.primitives.asymmetric import rsa, padding
from chery_vehicle_sdk import stsp, BusinessError, ProtocolError, UnsupportedFeature
from test_sdk import client_for, Response, VIN

class STSPTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.key = rsa.generate_private_key(public_exponent=65537, key_size=2048)

    def auth_response(self, value):
        raw=stsp.compact(value).encode();n=self.key.private_numbers();parts=[]
        for i in range(0,len(raw),245):
            chunk=raw[i:i+245];block=b'\0\1'+b'\xff'*(253-len(chunk))+b'\0'+chunk
            parts.append(pow(int.from_bytes(block,'big'),n.d,n.public_numbers.n).to_bytes(256,'big'))
        return base64.b64encode(b''.join(parts)).decode()

    def test_platform_state_permissions_encryption_and_memory_only_auth(self):
        count={'auth':0,'read':0}
        config=json.loads(stsp.files('chery_vehicle_sdk').joinpath('stsp_defaults.json').read_text())
        auth={'aesKey':'synthetic-session-key','userId':'fixture-stsp-user'}
        def handler(method,url,kw):
            if url.endswith('/list'):
                return Response({'status':200,'data':[{'vin':VIN,'platform':2,'autMethod':'1,2','vehicleTypeId':'162'}]})
            body=kw['json'];path=body['apiCode']
            self.assertEqual(kw['headers']['Access_token'],'fixture-sdk')
            self.assertEqual(kw['headers']['X-BIZ-BRAND'],'chery')
            self.assertEqual(len(body['randomstr']),32)
            encrypted=base64.b64decode(body['body'])
            plain=self.key.decrypt(encrypted,padding.PKCS1v15()) if path==stsp.AUTH else stsp.aes(encrypted,stsp.derived_key(auth['aesKey']),False)
            signed={k:v for k,v in body.items() if k!='sign'};signed['body']=plain.decode()
            canonical=''.join(k+'='+signed[k].strip()+'&' for k in sorted(signed))+'secretKey='+config['app_secret']
            self.assertEqual(body['sign'],base64.b64encode(hashlib.sha256(canonical.encode()).digest()).decode().upper())
            request=json.loads(plain)
            if path==stsp.AUTH:
                count['auth']+=1;self.assertEqual(request['userId'],'fixture-stsp-user')
                encoded=self.auth_response(auth)
            else:
                count['read']+=1;self.assertEqual(request,{'userId':'fixture-stsp-user','vin':VIN})
                value={'vin':VIN,'soc':'70.40','electricEnduranceMileage':'135.0','latitude':'1','longitude':'2'} if path==stsp.STATE else {'funs':[]}
                encoded=base64.b64encode(stsp.aes(stsp.compact(value).encode(),stsp.derived_key(auth['aesKey']),True)).decode()
            encoded='\r\n'.join(encoded[i:i+76] for i in range(0,len(encoded),76))
            return Response({'status':'SUCCEED','errorCode':'200','apiCode':path,'body':encoded})
        c,h=client_for(handler);c.session.sdk={'sdk_token':'fixture-sdk','userId':'fixture','stspUserId':'fixture-stsp-user'}
        with patch.object(stsp,'load_der_public_key',return_value=self.key.public_key()):
            state=c.state(VIN);self.assertEqual(state.energy,{'battery_percent':70.4,'electric_range':135.0})
            self.assertNotIn('latitude',state.to_dict());self.assertNotIn('longitude',state.to_dict());self.assertNotIn('lat',state.to_dict())
            self.assertEqual(c.permissions(VIN),{'funs':[]})
            self.assertEqual(count,{'auth':1,'read':2})
            with self.assertRaises(UnsupportedFeature):c._submit({'vin':VIN,'platform':2},'pet_mode','unused',{})
            self.assertNotIn('aesKey',json.dumps(c.session.to_cache()))
            self.assertFalse(any('/asc/' in x[1] for x in h.calls))

    def test_failure_is_not_retried_or_sent_as_ntsp(self):
        def handler(method,url,kw):
            if url.endswith('/list'):return Response({'status':200,'data':[{'vin':VIN,'platform':2}]})
            self.assertTrue(url.endswith(stsp.AUTH))
            return Response({'status':'FAILED','errorCode':'501','errorMessage':'Invalid Parameter','extMessage':'fixture detail'})
        c,h=client_for(handler);c.session.sdk={'sdk_token':'fixture-sdk','userId':'fixture','stspUserId':'fixture-stsp-user'}
        with self.assertRaises(BusinessError) as caught:c.state(VIN)
        self.assertIn('fixture detail',caught.exception.server_message)
        self.assertEqual(len(h.calls),2)
        self.assertIsNone(c._stsp_session)
        with self.assertRaises(ProtocolError):stsp.rsa_response(b'x',self.key.public_key())

    def test_stsp_lock_enums_are_not_ntsp_enums(self):
        self.assertEqual(stsp.normalize_state({'doorLock':1,'trunkDoor':2})['doorLock'],'0')
        self.assertEqual(stsp.normalize_state({'doorLock':2,'trunkDoor':1})['doorLock'],'1')
        self.assertEqual(stsp.normalize_state({'doorLock':1})['stspRawDoorLock'],1)
        self.assertEqual(stsp.normalize_state({'doorLock':-1})['doorLock'],'0xFFFF')

    def test_control_mapping_and_ticket_receipts(self):
        from chery_vehicle_sdk.models import CommandTicket
        self.assertEqual(stsp.command('lock', {}), {'code':'Fortification','value':'0'})
        air=stsp.command('air', {'airType':'0','airControlType':'1','temperature':'24'})
        self.assertEqual(air['extCmd'], [{'code':'mainAcTemperature','value':24.0},{'code':'viceAcTemperature','value':24.0}])
        self.assertEqual(stsp.command('air', {'airControlType':'0'}), {'code':'AutoAirConditioner','value':0})
        for action, params in [('pet_mode',{}),('air',{'airControlType':'1','airPurControlType':'1'})]:
            with self.assertRaises(UnsupportedFeature):stsp.command(action,params)
        ticket=CommandTicket(VIN,'fixture-send','lock',platform=2)
        for raw,state in [('CMD_SUCCEED','success'),('CMD_START_SUCCEED','success'),('CMD_PROCESSING','pending'),('CMD_FAILED','failed')]:
            result=stsp.receipt({'sendId':ticket.seq,'status':raw,'failedReason':'Tbox上报：执行超时'},ticket)
            self.assertEqual(result.status,state)
            self.assertEqual(result.message,'执行超时')
        with self.assertRaises(ProtocolError):stsp.receipt({'sendId':'another','status':'CMD_SUCCEED'},ticket)

    def test_submission_uses_server_ticket_and_never_retries_uncertain(self):
        from chery_vehicle_sdk import CommandUncertain
        from chery_vehicle_sdk.errors import TransportError
        c,_=client_for(lambda *a: None)
        car={'vin':VIN,'platform':2}
        with patch.object(stsp,'read',return_value={'sendId':'fixture-send'}) as call:
            ticket=c._submit(car,'lock','unused',{})
            self.assertEqual((ticket.platform,ticket.seq),(2,'fixture-send'))
            self.assertEqual(call.call_args.args[1],stsp.CONTROL)
            self.assertEqual(call.call_args.args[3]['command'],{'code':'Fortification','value':'0'})
        def lost(*args,**kwargs):
            args[4]()
            raise TransportError('fixture network failure')
        with patch.object(stsp,'read',side_effect=lost) as call:
            with self.assertRaises(CommandUncertain):c._submit(car,'lock','unused',{})
            self.assertEqual(call.call_count,1)

    def test_experimental_controls_and_raw_bounds(self):
        self.assertEqual(stsp.command('unlock',{}),{'code':'Fortification','value':'1'})
        for action,p,code,v in [('engine_start',{'controlType':'1','times':15},'StartVehicle',1),('engine_stop',{'controlType':'0'},'StartVehicle',2),('tailgate_close',{'controlType':'0'},'TRUNK_DOOR',2),('window_close',{'controlType':'0'},'WINDOW_ALL',2),('window_vent',{'controlType':'2'},'WINDOW_ALL',1),('vehicle_start_control',{},'REMOTE_START_UP',0)]:
            self.assertEqual(stsp.command(action,p),{'code':code,'value':v})
        self.assertEqual(len(stsp.command('window_open',{'controlType':'1'})['extCmd']),4)
        raw={'code':'BATTERY_BAG_HEAT','preOutTime':1}
        self.assertEqual(stsp.validate_command(raw),raw)
        for value in [{'code':''},{'code':'x','extCmd':{}},{'code':'x','value':float('nan')},{'code':'x','value':{}},{'code':'x','extCmd':[{'code':'y'}]*33}]:
            with self.assertRaises(ValueError):stsp.validate_command(value)
        c,_=client_for(lambda *a:None)
        with patch.object(c,'vehicle',return_value={'vin':VIN,'platform':2}),patch.object(stsp,'read',return_value={'sendId':'fixture-raw'}) as send:
            ticket=c.submit_stsp_experimental(VIN,{'code':'REMOTE_START_UP','value':0})
            self.assertEqual(ticket.platform,2)
            self.assertEqual(send.call_args.args[3],{'modelCode':'KX65EV','pcode':'','command':{'code':'REMOTE_START_UP','value':0}})
        with patch.object(c,'vehicle',return_value={'vin':VIN,'platform':0}),patch.object(stsp,'read') as send:
            with self.assertRaises(UnsupportedFeature):c.submit_stsp_experimental(VIN,raw)
            send.assert_not_called()

    def test_raw_transport_uses_nested_protocol_command_and_server_receipt(self):
        auth={'aesKey':'synthetic-session-key','userId':'fixture-stsp-user'}
        key=stsp.derived_key(auth['aesKey'])
        calls=[]
        def handler(method,url,kw):
            if url.endswith('/list'):
                return Response({'status':200,'data':[{'vin':VIN,'platform':2}]})
            fields=kw['json'];path=fields['apiCode'];calls.append(path)
            if path==stsp.AUTH:
                encoded=self.auth_response(auth)
            else:
                body=json.loads(stsp.aes(base64.b64decode(fields['body']),key,False))
                self.assertEqual(body['userId'],'fixture-stsp-user');self.assertEqual(body['vin'],VIN)
                if path==stsp.CONTROL:
                    self.assertEqual(body,{'userId':'fixture-stsp-user','vin':VIN,'modelCode':'KX65EV','pcode':'','command':{'code':'StartVehicle','value':2}})
                    result={'sendId':'fixture-transport','isAuth':'1'}
                else:
                    self.assertEqual(path,stsp.RESULT);self.assertEqual(body['sendId'],'fixture-transport')
                    result={'sendId':'fixture-transport','status':'CMD_FAILED','failedReason':'fixture denied'}
                encoded=base64.b64encode(stsp.aes(stsp.compact(result).encode(),key,True)).decode()
            return Response({'status':'SUCCEED','errorCode':'200','apiCode':path,'body':encoded})
        c,_=client_for(handler);c.session.sdk={'sdk_token':'fixture-sdk','userId':'fixture','stspUserId':'fixture-stsp-user'}
        with patch.object(stsp,'load_der_public_key',return_value=self.key.public_key()):
            ticket=c.submit_stsp_experimental(VIN,{'code':'StartVehicle','value':2})
            result=c.command_result(ticket)
        self.assertEqual(result.status,'failed');self.assertEqual(result.message,'fixture denied')
        self.assertEqual(calls,[stsp.AUTH,stsp.CONTROL,stsp.RESULT])
