import base64
import json
import os
import tempfile
from pathlib import Path
import unittest
from unittest.mock import patch
import requests
from chery_vehicle_sdk import *
from chery_vehicle_sdk.crypto import aes_cbc, app_encrypt, canonical_body, login_password, ntsp_sign
from chery_vehicle_sdk.errors import CommandUncertain, CommandTimeout

VIN = "LVVTEST0000000001"
CONFIG = Config(auth_base="https://auth.invalid", bff_base="https://bff.invalid", ntsp_base="https://ntsp.invalid",
                app_body_key_base64=base64.b64encode(b"0123456789abcdef").decode(), ntsp_app_secret="synthetic-secret")
CAR = {"vin": VIN, "platform": 0, "vehicleTypeId": "test-model", "autMethod": "1,2"}

class Response:
    status_code = 200
    def __init__(self, data): self.data = data
    def json(self): return self.data

class FakeHTTP:
    def __init__(self, handler): self.handler, self.calls = handler, []
    def request(self, method, url, **kwargs):
        self.calls.append((method, url, kwargs))
        return self.handler(method, url, kwargs)
    def close(self): pass


def client_for(handler):
    http = FakeHTTP(handler)
    client = CheryClient(config=CONFIG, http=http)
    client.session = Session(phone="10000000000", app={"accessToken": "synthetic-app", "refreshToken": "synthetic-refresh"},
                             sdk={"sdk_token": "synthetic-sdk", "userId": "test-user"})
    return client, http

class CryptoTests(unittest.TestCase):
    def test_nist_cbc_first_block(self):
        key = bytes.fromhex("2b7e151628aed2a6abf7158809cf4f3c")
        iv = bytes.fromhex("000102030405060708090a0b0c0d0e0f")
        plain = bytes.fromhex("6bc1bee22e409f96e93d7e117393172a")
        self.assertEqual(aes_cbc(plain, key, iv)[:16].hex(), "7649abac8119b246cee98e9b12e9197d")

    def test_canonicalization_matches_apk_array_rules(self):
        self.assertEqual(canonical_body({"vin": VIN, "authType": [1, 2], "flag": True}),
                         "authType=12&flag=true&vin=" + VIN + "&")
        self.assertEqual(canonical_body({"x": [{"b": 2, "a": 1}, {"c": 3}]}), "x=a=1&b=2c=3&")
        with self.assertRaises(ValueError): canonical_body({"a": [[1]]})

    def test_app_envelope_and_login_layers_are_distinct(self):
        key = b"0123456789abcdef"; iv = b"fedcba9876543210"
        blob = base64.b64decode(app_encrypt("test", key, iv).replace("-", "+"))
        self.assertEqual(blob[:16], iv)
        login = base64.b64decode(login_password("test", key.decode(), iv.decode()))
        self.assertNotEqual(login, blob)
        self.assertEqual(len(blob) % 16, 0)

class ClientTests(unittest.TestCase):
    def test_password_login_cache_excludes_password(self):
        store=MemoryStore()
        def handler(m,u,k):
            self.assertNotIn('password', k.get('params', {}))
            if u.endswith('/secret'):
                return Response({'status':200,'data':{'random':'0123456789abcdef','iv':'fedcba9876543210'}})
            return Response({'status':200,'data':{'accessToken':'synthetic-login-token','refreshToken':'synthetic-login-refresh'}})
        http=FakeHTTP(handler)
        client=CheryClient(config=CONFIG,store=store,http=http)
        client.login('10000000000','synthetic-password')
        saved=store.load()
        self.assertEqual(saved['app']['accessToken'],'synthetic-login-token')
        self.assertNotIn('synthetic-password',json.dumps(saved))
        self.assertEqual(len(http.calls),2)
        self.assertNotIn('synthetic-password',http.calls[-1][2]['data'])

    def test_second_401_stops_after_one_refresh(self):
        def handler(m,u,k):
            if u.endswith('/refresh-token'):
                return Response({'status':200,'data':{'accessToken':'synthetic-new'}})
            return Response({'status':401})
        client,http=client_for(handler)
        with self.assertRaises(AuthenticationError):client.vehicles()
        self.assertEqual(len(http.calls),3)

    def test_state_binds_vin_and_raw_sdk_header(self):
        def handler(method, url, kw):
            if url.endswith("/list"): return Response({"status": 200, "data": [CAR]})
            self.assertEqual(kw['headers']['Authorization'], 'synthetic-sdk')
            self.assertEqual(kw['json'], {'vin': VIN})
            self.assertFalse(kw['allow_redirects'])
            return Response({'code':'000000','body':{'vin': VIN, 'doorLock':'0','airState':'1','time':'2026-01-01 00:00:00','lat':'synthetic-location'}})
        client, http = client_for(handler)
        state = client.state()
        self.assertEqual(state.summary()['door_lock'], 'locked')
        self.assertEqual(state.summary()['air'], 'off')
        self.assertNotIn('lat', state.to_dict())
        self.assertNotIn('vin', state.to_dict())

    def test_mismatched_vin_is_rejected(self):
        client, _ = client_for(lambda m,u,k: Response({'status':200,'data':[CAR]}) if u.endswith('/list') else Response({'code':'000000','body':{'vin':'OTHER'}}))
        with self.assertRaises(ProtocolError): client.state()

    def test_multicar_never_sends_command_without_selection(self):
        client, http = client_for(lambda m,u,k: Response({'status':200,'data':[CAR,dict(CAR,vin='LVVTEST0000000002')]}))
        with self.assertRaises(ValueError): client.lock()
        self.assertEqual(len(http.calls), 1)

    def test_stsp_missing_identity_refused_before_native_request(self):
        client, http = client_for(lambda m,u,k: Response({'status':200,'data':[dict(CAR,platform=2)]}))
        with self.assertRaises(AuthenticationError): client.state()
        self.assertEqual(len(http.calls), 1)

    def test_lock_timeout_is_not_retried(self):
        def handler(m,u,k):
            if u.endswith('/list'): return Response({'status':200,'data':[CAR]})
            self.assertEqual(k['json']['lockType'], '0')
            raise requests.Timeout('synthetic failure with no credentials')
        client,http=client_for(handler)
        with self.assertRaises(CommandUncertain) as context: client.lock()
        self.assertFalse(context.exception.ticket.accepted)
        self.assertTrue(context.exception.ticket.seq.startswith(VIN+'-'))
        self.assertEqual(sum('/lockControl' in u for m,u,k in http.calls),1)

    def test_acceptance_then_intermediate_then_final_exact_seq(self):
        holder={}; queries=[('wrong-seq','2','0'),(None,'2','0'),('match','2','1'),('match','2','0')]
        def handler(m,u,k):
            if u.endswith('/list'):return Response({'status':200,'data':[CAR]})
            if u.endswith('/lockControl'):
                holder['seq']=k['json']['seq'];return Response({'code':'A00079'})
            seq,result,has=queries.pop(0)
            return Response({'code':'000000','body':json.dumps({'content':{'vin':VIN,'data':{'seq':holder['seq'] if seq=='match' else seq,'result':result,'hasAsy':has}}})})
        client,http=client_for(handler);ticket=client.lock()
        self.assertTrue(ticket.accepted)
        self.assertEqual([client.command_result(ticket).status for _ in range(4)],['pending','pending','intermediate','success'])
        self.assertEqual(sum('/lockControl' in u for m,u,k in http.calls),1)

    def test_failure_receipt_preserved(self):
        ticket=CommandTicket(VIN,VIN+'-1','lock')
        client,_=client_for(lambda m,u,k:Response({'code':'000000','body':{'content':{'data':{'seq':ticket.seq,'result':'3','reason':[{'code':'test-error'}]}}}}))
        result=client.command_result(ticket)
        self.assertEqual(result.status,'failed');self.assertFalse(result.succeeded)
        self.assertEqual(result.reasons[0]['code'],'test-error')

    def test_wait_timeout_does_not_submit(self):
        client,http=client_for(lambda m,u,k:Response({'code':'000000'}))
        with patch('chery_vehicle_sdk.client.time.monotonic',side_effect=[0,0,2]):
            with self.assertRaises(CommandTimeout):client.wait_for_command(CommandTicket(VIN,VIN+'-1','lock'),timeout=1)
        self.assertEqual(len(http.calls),1)
        self.assertIn('/control/result',http.calls[0][1])

    def test_app_401_refresh_once_on_read(self):
        attempts={'list':0}
        def handler(m,u,k):
            if u.endswith('/refresh-token'):return Response({'status':200,'data':{'accessToken':'synthetic-new','refreshToken':'synthetic-rotated'}})
            attempts['list']+=1
            return Response({'status':401}) if attempts['list']==1 else Response({'status':200,'data':[CAR]})
        client,http=client_for(handler)
        self.assertEqual(client.vehicles(),[CAR])
        self.assertEqual(client.session.app['accessToken'],'synthetic-new')
        self.assertEqual(len(http.calls),3)

    def test_unverified_and_write_routes_require_explicit_api(self):
        client,http=client_for(lambda *a:None)
        with self.assertRaises(UnsupportedFeature):client.unlock()
        with self.assertRaises(UnsupportedFeature):client.query_ntsp('/asd/v1/vehicle/drive/record/delete')
        with self.assertRaises(UnsupportedFeature):client.submit_unverified('air',{'airType':1})
        self.assertFalse(http.calls)

class StoreTests(unittest.TestCase):
    def test_password_never_serialized_and_session_repr_is_opaque(self):
        store=MemoryStore()
        with self.assertRaises(ValueError):store.save({'app':{'password':'test'}})
        session=Session(phone='10000000000',app={'accessToken':'synthetic-token','password':'must-not-save'})
        store.save(session.to_cache());self.assertNotIn('password',store.load()['app'])
        self.assertNotIn('synthetic-token',repr(session))
        self.assertNotIn('synthetic-secret',repr(CONFIG))

    def test_encrypted_file_roundtrip_wrong_passphrase_and_tamper(self):
        with tempfile.TemporaryDirectory() as d:
            path=os.path.join(d,'cache.session');store=EncryptedFileStore(path,'synthetic passphrase')
            data=Session(app={'accessToken':'synthetic-token'}).to_cache();store.save(data)
            self.assertNotIn(b'synthetic-token',Path(path).read_bytes())
            self.assertEqual(EncryptedFileStore(path,'synthetic passphrase').load(),data)
            with self.assertRaises(AuthenticationError):EncryptedFileStore(path,'wrong').load()
            raw=bytearray(Path(path).read_bytes());raw[-5]^=1
            with open(path,'wb') as f:f.write(raw)
            with self.assertRaises(AuthenticationError):store.load()
            store.clear();self.assertIsNone(store.load())

if __name__=='__main__':unittest.main()

class ControlV2Tests(unittest.TestCase):
    def test_engine_and_window_wire_format(self):
        bodies=[]
        def handle(m,u,k):
            if u.endswith('/list'): return Response({'status':200,'data':[CAR]})
            bodies.append(k['json']);return Response({'code':'A00079'})
        c,h=client_for(handle)
        self.assertTrue(c.start_engine().accepted)
        self.assertEqual(bodies[-1]['times'],15)
        self.assertEqual(bodies[-1]['controlType'],'1')
        for mode,value in [('close','0'),('open','1'),('vent','2')]:
            c.control_windows(mode);self.assertEqual(bodies[-1]['controlType'],value)
        self.assertEqual(len(bodies),4)
    def test_invalid_controls_make_no_requests(self):
        c,h=client_for(lambda *a: None)
        for minutes in [0,-1,True,1.5,'15']:
            with self.assertRaises(ValueError):c.start_engine(minutes=minutes)
        with self.assertRaises(ValueError):c.control_windows('invalid')
        with self.assertRaises(UnsupportedFeature):c.stop_engine()
        for action,params in [('engine',{'controlType':'1'}),('air',{'airControlType':'1','times':15}),('front_windshield',{'frontWindshieldHeat':'1'}),('sunroof',{'controlType':'1'})]:
            with self.assertRaises(ValueError):c.submit_unverified(action,params,allow_unverified=True)
        self.assertEqual(h.calls,[])
    def test_business_message_preserved_without_automatic_logging(self):
        c,h=client_for(lambda m,u,k:Response({'status':200,'data':[CAR]}) if u.endswith('/list') else Response({'code':'A08810','message':'synthetic diagnostic'}))
        with self.assertRaises(BusinessError) as caught:c.start_engine()
        self.assertEqual(caught.exception.server_message,'synthetic diagnostic')
        self.assertNotIn('synthetic diagnostic',str(caught.exception))
        self.assertEqual(len(h.calls),2)
