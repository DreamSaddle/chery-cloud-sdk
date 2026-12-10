"""Independent Jetour Java-compatible STSP read adapter; no account login or controls."""
import base64
import copy
import hashlib
import json
import re
import threading
from importlib.resources import files
from urllib.parse import urlsplit

import requests
from cryptography.hazmat.primitives.asymmetric import padding
from cryptography.hazmat.primitives.serialization import load_der_public_key

from .errors import AuthenticationError, BusinessError, ProtocolError, TransportError
from .stsp import aes, compact, derived_key, envelope, rsa_response

AUTH = '/app-vehicle/v1/appKey/sdkAuth'
VEHICLES = '/app-btkey/v1/btKey/queryBindList'
STATE = '/app-vehicle/v2/appVehicle/queryVehStatusEV'
PERMISSIONS = '/app-vehicle/v1/appVehicle/getVehFuns'
_ROUTES = frozenset((AUTH, VEHICLES, STATE, PERMISSIONS))
_RESPONSE_PREFIX = '/jetour.mychery.com:86'


def _text(value, name, maximum=8192):
    if not isinstance(value, str) or not value or len(value) > maximum or any(not 33 <= ord(c) <= 126 for c in value):
        raise ValueError('Invalid Jetour ' + name)
    return value


def _vin(value):
    if not isinstance(value, str) or not value.isascii():
        raise ValueError('Invalid VIN')
    result = value.strip().upper()
    if not re.fullmatch(r'[A-HJ-NPR-Z0-9]{17}', result):
        raise ValueError('Invalid VIN')
    return result


def _identity(value):
    if type(value) is int and 0 <= value <= 9007199254740991:
        return str(value)
    if isinstance(value, str):
        try:
            return _text(value, 'authenticated user', 256)
        except ValueError:
            pass
    raise ProtocolError('Invalid Jetour account identifier')


def normalize_jetour_stsp_state(raw):
    """Preserve raw data; use the observed Jetour bool lock field, not unlockStatus."""
    if not isinstance(raw, dict):
        raise ProtocolError('Jetour state must be an object')
    out = copy.deepcopy(raw)
    if 'doorLock' in raw:
        out['stspRawDoorLock'] = copy.deepcopy(raw['doorLock'])
    lock = raw.get('lockParameter')
    out['doorLock'] = '0' if lock is True else '1' if lock is False else '0xFFFF'
    for source, target in [('lfbfDoor', 'frontLeftDoor'), ('rhbfDoor', 'frontRightDoor'),
                           ('lrbfDoor', 'backLeftDoor'), ('rrbfDoor', 'backRightDoor')]:
        value = raw.get(source)
        out[target] = value if type(value) in (str, int) and value in ('0', '1', 0, 1) else '0xFFFF'
    if 'trunkDoor' in raw:
        out['stspRawTrunkDoor'] = copy.deepcopy(raw['trunkDoor'])
        trunk = raw['trunkDoor']
        out['trunkDoor'] = {'1': '1', '2': '0'}.get(str(trunk), '0xFFFF') if type(trunk) in (str, int) else '0xFFFF'
    for source, target in [('soc', 'electricitySurplus'), ('electricEnduranceMileage', 'electricitymileage'),
                           ('latitude', 'lat'), ('longitude', 'lon')]:
        if source in raw:
            out[target] = copy.deepcopy(raw[source])
    out.pop('latitude', None)
    out.pop('longitude', None)
    return out


class JetourSTSPClient:
    """Uses the supplied Jetour SDK token with its own account/device-bound AES session.

    The default profile follows the supplied Java implementation, not the historical iOS appId.
    Construction/update do not perform HTTP. All requests are single attempts and fixed read routes.
    """
    def __init__(self, *, sdk_token, device_id, config=None, http=None, timeout=20):
        defaults = json.loads(files('chery_vehicle_sdk').joinpath('stsp_defaults.json').read_text()) if config is None else config
        self._config = copy.deepcopy(defaults)
        if not isinstance(self._config, dict):
            raise ValueError('Invalid Jetour STSP configuration')
        parsed = urlsplit(self._config.get('base_url', ''))
        if parsed.scheme != 'https' or not parsed.netloc or parsed.username or parsed.password or parsed.query or parsed.fragment or parsed.path not in ('', '/'):
            raise ValueError('Jetour STSP requires an HTTPS origin')
        _text(self._config.get('app_id'), 'app id', 256)
        _text(self._config.get('app_secret'), 'app configuration', 4096)
        self._key = load_der_public_key(base64.b64decode(self._config['public_key_base64'], validate=True))
        if not hasattr(self._key, 'encrypt') or self._key.key_size != 2048:
            raise ValueError('Jetour requires an RSA2048 key')
        if isinstance(timeout, bool) or not isinstance(timeout, (int, float)) or not 0 < timeout <= 120:
            raise ValueError('Invalid timeout')
        self._lock = threading.RLock()
        self._sdk_token = _text(sdk_token, 'SDK token')
        self._device_id = _text(device_id, 'device ID', 256)
        self._auth = None
        self.timeout = timeout
        self.http = http if http is not None else requests.Session()
        if http is None:
            self.http.trust_env = False
    def __repr__(self):
        return 'JetourSTSPClient([redacted])'

    def update_credentials(self, *, sdk_token, device_id):
        token = _text(sdk_token, 'SDK token')
        device = _text(device_id, 'device ID', 256)
        with self._lock:
            self._sdk_token, self._device_id = token, device
            self._auth = None

    def close(self):
        with self._lock:
            self._auth = None
            self.http.close()

    def __enter__(self):
        return self

    def __exit__(self, *args):
        self.close()

    def _request(self, path, body, *, key=None):
        if path not in _ROUTES:
            raise ValueError('Unsupported Jetour read route')
        plain = compact(body).encode('utf-8')
        encrypted = self._key.encrypt(plain, padding.PKCS1v15()) if key is None else aes(plain, key, True)
        wire = envelope(self._config, path, body, encrypted)
        headers = {'Content-Type': 'application/json; charset=utf-8', 'User-Agent': 'okhttp/4.12.0',
                   'Access_token': self._sdk_token, 'tenantId': 'jetour', 'channelCode': 'jetour',
                   'channel_code': 'jetour', 'X-BIZ-BRAND': 'jetour'}
        try:
            response = self.http.request('POST', self._config['base_url'].rstrip('/') + path,
                                         headers=headers, json=wire, timeout=self.timeout, allow_redirects=False)
        except requests.RequestException:
            raise TransportError('Jetour STSP transport failed; request not retried') from None
        if response.status_code == 401:
            self._auth = None
            raise AuthenticationError('Jetour STSP HTTP 401')
        if response.status_code != 200:
            raise TransportError('Jetour STSP HTTP status ' + str(response.status_code))
        if len(response.content) > 1024 * 1024:
            raise ProtocolError('Jetour STSP response exceeds limit')
        try:
            value = response.json()
        except (TypeError, ValueError):
            raise ProtocolError('Jetour STSP response is not JSON') from None
        if not isinstance(value, dict):
            raise ProtocolError('Jetour STSP response must be an object')
        if value.get('status') != 'SUCCEED' or str(value.get('errorCode')) != '200':
            message = '；'.join(str(value[k]) for k in ('errorMessage', 'extMessage') if value.get(k))
            raise BusinessError(value.get('errorCode', 'missing'), path, server_message=message)
        route = value.get('apiCode')
        if route is not None and route not in (path, _RESPONSE_PREFIX + path):
            raise ProtocolError('Jetour STSP response route mismatch')
        try:
            carrier = value['body']
            if not isinstance(carrier, str):
                raise ValueError()
            data = base64.b64decode(re.sub(r'[ \t\r\n]', '', carrier), validate=True)
            opened = rsa_response(data, self._key) if key is None else aes(data, key, False)
            clear = json.loads(opened)
        except (KeyError, TypeError, ValueError):
            raise ProtocolError('Invalid Jetour STSP response body') from None
        if not isinstance(clear, dict):
            raise ProtocolError('Jetour STSP payload must be an object')
        return clear

    def _ensure_auth(self):
        if self._auth is None:
            auth = self._request(AUTH, {'userId': '', 'phoneSn': hashlib.md5(self._device_id.encode()).hexdigest(),
                                        'osType': 'ANDROID', 'osVersion': '33', 'deviceToken': ''})
            user, key = auth.get('userId'), auth.get('aesKey')
            if not isinstance(key, str) or not key:
                raise ProtocolError('Jetour sdkAuth is missing userId/aesKey')
            self._auth = {'userId': _identity(user), 'key': derived_key(_text(key, 'session key', 4096))}
        return self._auth

    def _check_returned_user(self, payload):
        if 'userId' in payload and _identity(payload['userId']) != self._ensure_auth()['userId']:
            raise ProtocolError('Jetour response account mismatch')

    def sdk_auth(self):
        """Only expose the account identifier, never its AES material."""
        with self._lock:
            return {'userId': self._ensure_auth()['userId']}

    def vehicles(self):
        with self._lock:
            auth = self._ensure_auth()
            data = self._request(VEHICLES, {'brandCode': 'JETOUR', 'userId': auth['userId']}, key=auth['key'])
            self._check_returned_user(data)
            if any(not isinstance(data.get(key), list) for key in ('bindDtos', 'grantDtos')):
                raise ProtocolError('Jetour vehicle lists are missing')
            if len(data['bindDtos']) + len(data['grantDtos']) > 4096:
                raise ProtocolError('Jetour vehicle list exceeds limit')
            result = {}
            for key, label in (('bindDtos', 'bound'), ('grantDtos', 'granted')):
                seen = set()
                for row in data[key]:
                    if not isinstance(row, dict) or not isinstance(row.get('vin'), str):
                        raise ProtocolError('Malformed Jetour vehicle')
                    try:
                        vin = _vin(row['vin'])
                    except ValueError:
                        raise ProtocolError('Malformed Jetour vehicle VIN') from None
                    if row['vin'] != vin:
                        raise ProtocolError('Noncanonical Jetour vehicle VIN')
                    if vin in seen:
                        raise ProtocolError('Duplicate Jetour vehicle in one list')
                    seen.add(vin)
                    if vin not in result:
                        result[vin] = copy.deepcopy(row)
                        result[vin]['jetourListSources'] = []
                    if label not in result[vin]['jetourListSources']:
                        result[vin]['jetourListSources'].append(label)
            return list(result.values())

    def _bound_read(self, path, vin):
        with self._lock:
            vin = _vin(vin)
            if not any(row['vin'] == vin for row in self.vehicles()):
                raise AuthenticationError('Vehicle not in current Jetour account list')
            auth = self._ensure_auth()
            result = self._request(path, {'userId': auth['userId'], 'vin': vin}, key=auth['key'])
            self._check_returned_user(result)
            if (path == STATE and result.get('vin') != vin) or ('vin' in result and result['vin'] != vin):
                raise ProtocolError('Jetour response VIN mismatch')
            return normalize_jetour_stsp_state(result) if path == STATE else result

    def state(self, vin):
        return self._bound_read(STATE, vin)

    def permissions(self, vin):
        return self._bound_read(PERMISSIONS, vin)
