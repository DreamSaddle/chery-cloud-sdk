import json
import unittest
from pathlib import Path
import requests
from chery_vehicle_sdk import ZhiyunClient, ZhiyunSession, ZhiyunError, prepare_zhiyun_command
VIN = 'LAAAAAAAAAAAAAAAA'
class HTTP:
    def __init__(self, replies): self.replies, self.calls = list(replies), []
    def post(self, url, **kwargs):
        self.calls.append((url, kwargs))
        value = self.replies.pop(0)
        if isinstance(value, Exception): raise value
        class Response:
            status_code = 200
            def json(self): return value
        return Response()
class ZhiyunTests(unittest.TestCase):
    cars = {'resultCode':'0200','data':{'vehicleList':[{'vin':VIN}]}}
    accepted = {'resultCode':'0200','data':{'result':'1','seq':'fixture-seq'}}
    def client(self, replies):
        h=HTTP(replies);return ZhiyunClient(ZhiyunSession('own-device','fixture-session'),h),h
    def state(self, result, seq='fixture-seq', vin=VIN): return {'resultCode':'0200','data':{'vin':vin,'seq':seq,'result':result,'msg':'fixture','hasAsy':'0'}}
    def test_vectors(self):
        root=Path(__file__).resolve().parent
        for case in json.loads((root/'zhiyun_vectors.json').read_text())['cases']:
            with self.subTest(case['action']): self.assertEqual(prepare_zhiyun_command(case['action'],**case['params']),(case['instruction'],case['expected']))
        for action,params in [('engine_on',{'minutes':True}),('air_on',{'temperature':24.5}),('sunroof_open',{'sunroof_type':2}),('air_on',{'air_type':0})]:
            with self.assertRaises(ZhiyunError): prepare_zhiyun_command(action,**params)
    def test_ticket_matching_and_retry_barrier(self):
        c,h=self.client([self.cars,self.accepted,self.state('0','old'),self.state('0',vin='LVVTEST0000000000'),self.state('0')])
        t=c.submit('engine_on',VIN)
        with self.assertRaises(ZhiyunError) as e: c.submit('engine_on',VIN)
        self.assertEqual(e.exception.kind,'unresolved')
        self.assertEqual(c.receipt(t).status,'pending');self.assertEqual(c.receipt(t).status,'pending')
        self.assertEqual(c.receipt(t).status,'succeeded');self.assertIsNone(c.outstanding_ticket)
        d=h.calls[1][1]['json']['data'];self.assertEqual(d['passwordType'],'2');self.assertNotIn('safePasswd',d)
    def test_special_receipts_and_restore(self):
        c,h=self.client([self.cars,self.accepted,self.state('5')]);t=c.submit('window_vent',VIN)
        self.assertEqual(c.receipt(t).status,'requires_vehicle_confirmation')
        c2,_=self.client([]);c2.restore_ticket(t)
        with self.assertRaises(ZhiyunError):c2.submit('lock',VIN)
        c2.acknowledge_vehicle_checked()
    def test_uncertain_never_retries(self):
        for reply in [requests.ConnectionError(),{'resultCode':'0200','data':{'result':'1'}},{'bad':'value'}]:
            c,h=self.client([self.cars,reply])
            with self.assertRaises(ZhiyunError) as e:c.submit('lock',VIN)
            self.assertEqual(e.exception.kind,'uncertain')
            with self.assertRaises(ZhiyunError):c.submit('lock',VIN)
            self.assertEqual(len(h.calls),2)
    def test_login_challenge_and_session_invalidation(self):
        c,h=self.client([{'resultCode':'0200'},{'resultCode':'0843','resultMsg':'device challenge'}])
        with self.assertRaises(ZhiyunError) as e:c.login('00000000000','123456')
        self.assertEqual(e.exception.code,'0843');self.assertEqual(len(h.calls),2)
        self.assertTrue(all(call[1]['json']['globalId']=='' for call in h.calls))
        c,h=self.client([{'resultCode':'0406'}])
        with self.assertRaises(ZhiyunError):c.vehicles()
        self.assertEqual(c.export_session().global_id,'')
    def test_session_protocol_and_redaction(self):
        c,_=self.client([]);s=c.export_session();self.assertEqual(ZhiyunSession.from_dict(s.to_dict()).device_id,s.device_id)
        self.assertNotIn('fixture-session',repr(s))
        with self.assertRaises(ZhiyunError):ZhiyunSession.from_dict({'device_id':'x','global_id':'x'})
