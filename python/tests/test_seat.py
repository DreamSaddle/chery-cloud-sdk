"""Offline original seat serializer contracts; no vehicle traffic."""
import unittest
from chery_vehicle_sdk import dtsp, stsp
from chery_vehicle_sdk.control_catalog import prepare_control
from chery_vehicle_sdk.errors import UnsupportedFeature


class SeatMappingTests(unittest.TestCase):
    def test_dtsp_all_positions_duration_and_no_air_switch(self):
        params = {key:'3' for key in ('mSeatHeating','pSeatHeating','mSeatAiry','pSeatAiry',
                  'blSeatHeating','bmSeatHeating','brSeatHeating','blSeatAiry','bmSeatAiry','brSeatAiry')}
        params['times'] = 7
        path, body = dtsp.translate('seat', prepare_control('seat', params))
        self.assertTrue(path.endswith('/vehicleCommand/airState'))
        self.assertEqual(body, {key:'3' for key in ('dSeatHeatingState','pSeatHeatingState',
            'dSeatVentilateState','pSeatVentilateState','lSeatHeatingState2','mSeatHeatingState2',
            'rSeatHeatingState2','lSeatVentilateState2','mSeatVentilateState2','rSeatVentilateState2')} | {'airTime':'7'})
        self.assertNotIn('airState', body)
        self.assertNotIn('airType', body)
        self.assertEqual(dtsp.translate('seat', {'mSeatHeating':'0'})[1], {'dSeatHeatingState':'0'})

    def test_stsp_selected_off_and_levels(self):
        self.assertEqual(stsp.command('seat', {'mSeatHeating':'0'}),
            {'code':'SEAT_HEATING','value':1,'extCmd':[{'code':'LEFTHEAT','value':8}]})
        heat = {'mSeatHeating':'1','pSeatHeating':'2','blSeatHeating':'3','bmSeatHeating':'0','brSeatHeating':'1'}
        self.assertEqual(stsp.command('seat', heat)['extCmd'], [
            {'code':'LEFTHEAT','value':1},{'code':'RIGHTHEAT','value':2},
            {'code':'BACKLEFTHEAT','value':3},{'code':'BACKMIDDLEHEAT','value':8},
            {'code':'BACKRIGHTHEAT','value':1}])
        self.assertEqual(stsp.command('seat', dict.fromkeys(heat, '0')), {'code':'SEAT_HEATING','value':2})
        self.assertEqual(stsp.command('seat', {'mSeatAiry':'0','pSeatAiry':'3'}),
            {'code':'SEAT_VEN','value':1,'extCmd':[{'code':'LEFTBLOW','value':8},{'code':'RIGHTBLOW','value':3}]})
        self.assertEqual(stsp.command('seat', {'mSeatAiry':'0','pSeatAiry':'0'})['value'], 1)

    def test_missing_or_invalid_seat_intent(self):
        for params in ({}, {'times':5}, {'mSeatHeating':'4'}, {'mSeatHeating':True}, {'mSeatHeating':1}):
            with self.subTest(params=params), self.assertRaises(ValueError):
                prepare_control('seat', params)
        self.assertEqual(prepare_control('seat', {'thrLeftSeatHeating':'4'}), {'thrLeftSeatHeating':'4'})
        for params in ({'times':5}, {}, {'mSeatHeating':'4'}, {'mSeatHeating':True}):
            with self.subTest(params=params), self.assertRaises(ValueError):
                dtsp.translate('seat', params)
        for key in ('thrLeftSeatHeating', 'thrRightSeatAiry', 'airControlType'):
            with self.assertRaises(UnsupportedFeature):dtsp.translate('seat', {key:'1'})
        for params in ({'mSeatHeating':'1','mSeatAiry':'2'}, {'blSeatAiry':'1'},
                       {'bmSeatAiry':'0'}, {'brSeatAiry':'2'}, {'thrLeftSeatHeating':'1'},
                       {'mSeatHeating':'1','times':5}):
            with self.subTest(params=params), self.assertRaises(UnsupportedFeature):stsp.command('seat', params)
        for params in ({}, {'mSeatHeating':'8'}, {'pSeatAiry':False}):
            with self.assertRaises(ValueError):stsp.command('seat', params)
