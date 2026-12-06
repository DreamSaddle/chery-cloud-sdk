"""Read-only example; login is interactive if no local session exists."""
import getpass
import sys
from chery_vehicle_sdk import CheryClient, MacOSKeychainStore, EncryptedFileStore

if sys.platform == "darwin":
    store = MacOSKeychainStore()
else:
    store = EncryptedFileStore("account.session", getpass.getpass("Cache passphrase: "))
with CheryClient(store=store) as client:
    if not client.restore():
        client.login(input("Mobile number: ").strip(), getpass.getpass("Password: "))
    print(client.state().summary())
