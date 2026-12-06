import json
import unittest
from pathlib import Path
from chery_vehicle_sdk import CheryClient, control_catalog
from chery_vehicle_sdk.control_catalog import prepare_control
from chery_vehicle_sdk.errors import UnsupportedFeature, CommandUncertain
from test_sdk import client_for, Response, CAR

class FullControlTests(unittest.TestCase):
    def test_golden_wire_cases(self):
        fixture=json.loads(Path(__file__).with_name('control_vectors.json').read_text())
        from chery_vehicle_sdk.crypto import canonical_body
        for edge in fixture['canonical_cases']: self.assertEqual(canonical_body(edge['body']),edge['expected'])
        cases=fixture['cases']
        for row in cases:
            with self.subTest(action=row['action']):
                seen=[]
                def handler(method,url,kw):
                    if 'car-manage/list' in url:return Response({'status':200,'data':[CAR]})
                    seen.append((url,kw));return Response({'code':'A00079'})
                c,h=client_for(handler);c.set_control_credential('opaque-test')
                ticket=getattr(c.controls,row['action'])(row['params'],allow_unverified=True)
                self.assertTrue(ticket.accepted)
                self.assertTrue(seen[0][0].endswith(row['path']))
                body=dict(seen[0][1]['json']);self.assertEqual(body.pop('vin'),CAR['vin']);self.assertEqual(body.pop('clientType'),1);self.assertEqual(body.pop('seq'),ticket.seq)
                self.assertEqual(body,row['expected'])
                self.assertEqual(seen[0][1]['headers']['x-Rc-Pwd'],'opaque-test')
                self.assertNotIn('x-Rc-Pwd',h.calls[0][2]['headers'])

    def test_nested_arrays_and_enum_fail_before_network(self):
        c,h=client_for(lambda *a:self.fail('network must not run'))
        bad=[('heating_control',{'mainSwitch':1,'airType':0}),('warm_power',{'value':'0'}),('warm_power',{'value':'2','code':'other'}),('charge_appoint_control',{'mainSwitch':1,'chargeAppointPlans':[{'switchStatus':'1','startTime':480}]}),('ota_upgrade_plan',{'otaTaskId':'synthetic','planList':['date']}),('eagle_eye_find_car',{'eagleEyeCtrlType':2}),('engine',{'controlType':'1','times':'15'}),('seat',{'vin':'other'})]
        for action,params in bad:
            with self.assertRaises(ValueError):c.submit_unverified(action,params,allow_unverified=True)
        with self.assertRaises(UnsupportedFeature):c.controls.warm_power({'value':'2'})
        with self.assertRaises(ValueError):c.set_control_credential('bad\r\nvalue')
        self.assertEqual(len(h.calls),0)

    def test_53_definitions_and_defensive_copies(self):
        catalog=control_catalog();self.assertEqual(len(catalog),53);self.assertEqual(len({v['path'] for v in catalog.values()}),47)
        catalog['warm_power']['constants']['code']='changed'
        self.assertEqual(prepare_control('warm_power',{'value':'2'})['code'],'keepWarm')
        c,h=client_for(lambda *a:Response({'status':200,'data':[]}));c.set_control_credential('opaque-test');c.clear_session();self.assertEqual(c._control_credential,'')

    def test_new_control_has_uncertain_ticket_and_no_retry(self):
        import requests
        def handler(m,u,k):
            if 'car-manage/list' in u:return Response({'status':200,'data':[CAR]})
            raise requests.Timeout()
        c,h=client_for(handler)
        with self.assertRaises(CommandUncertain) as error:c.controls.sentinel_mode({'controlType':1},allow_unverified=True)
        self.assertEqual(error.exception.ticket.action,'sentinel_mode');self.assertEqual(len(h.calls),2)
