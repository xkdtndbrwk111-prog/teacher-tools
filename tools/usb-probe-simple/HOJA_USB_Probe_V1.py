#!/usr/bin/env python3
"""HOJA read-only USB probe. Python 3.11+, no dependencies, no ADB commands."""
import argparse
import hashlib
import http.client
import ipaddress
import re
import socket
import ssl
import sys
import time


def probe(port, ip=None, pin=None, timeout=4.0):
    addr = ('127.0.0.1', port)
    t = time.monotonic()
    try:
        with socket.create_connection(addr, timeout=timeout):
            print(f'TCP PASS  {(time.monotonic()-t)*1000:.1f} ms', flush=True)
    except OSError as e:
        print(f'TCP FAIL  {type(e).__name__}'); return 1
    # Discovery handshake only: no HTTP or application credentials sent.
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    ctx.minimum_version = ssl.TLSVersion.TLSv1_2
    t = time.monotonic()
    try:
        with socket.create_connection(addr, timeout=timeout) as raw:
            with ctx.wrap_socket(raw, server_hostname=ip) as conn:
                der = conn.getpeercert(binary_form=True)
                print(f'TLS PASS  {conn.version()}  {(time.monotonic()-t)*1000:.1f} ms')
    except (OSError, ssl.SSLError) as e:
        print(f'TLS FAIL  {type(e).__name__}'); return 2
    if not der:
        print('TLS FAIL  no certificate'); return 2
    observed = hashlib.sha256(der).hexdigest()
    print('Observed SHA256:', observed)
    if not pin:
        print('TRANSPORT ONLY: certificate identity NOT verified; no HTTP sent.')
        return 0
    if observed != pin:
        print('PIN FAIL: certificate mismatch; no HTTP sent.'); return 3
    print('PIN PASS')
    # Trust only the independently pinned leaf, also check IP SAN and validity.
    trust = ssl.create_default_context(cadata=ssl.DER_cert_to_PEM_cert(der))
    trust.minimum_version = ssl.TLSVersion.TLSv1_2
    t = time.monotonic()
    try:
        with socket.create_connection(addr, timeout=timeout) as raw:
            with trust.wrap_socket(raw, server_hostname=ip) as conn:
                if hashlib.sha256(conn.getpeercert(binary_form=True)).hexdigest() != pin:
                    print('PIN FAIL: certificate changed; no HTTP sent.'); return 3
                print('IP SAN / validity PASS')
                host = f'{ip}:28864'
                request = f'GET /board/v1/me HTTP/1.1\r\nHost: {host}\r\nConnection: close\r\n\r\n'
                conn.sendall(request.encode('ascii'))
                response = http.client.HTTPResponse(conn)
                response.begin()
                code = response.status
                response.close()  # Do not read or display body.
                print(f'HTTP {code}  {(time.monotonic()-t)*1000:.1f} ms')
    except (OSError, ssl.SSLError, http.client.HTTPException, ValueError) as e:
        print(f'VERIFIED HTTPS FAIL  {type(e).__name__}'); return 4
    if code == 403:
        print('P5 REACHABILITY PASS: expected rejection without credentials.')
        print('PAIRING / authenticated board / game: NOT TESTED')
        return 0
    print('UNEXPECTED HTTP STATUS: inspect P5 configuration; do not proceed.'); return 5


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--port', type=int, required=True, help='Local port of the approved existing ADB forward to tcp:28866')
    p.add_argument('--ip', help='Independently confirmed P5 logical Wi-Fi IPv4 address (without port)')
    p.add_argument('--pin', help='Independently obtained P5 certificate SHA256, not discovery output')
    a = p.parse_args()
    if not 1 <= a.port <= 65535: p.error('invalid local port')
    if bool(a.ip) != bool(a.pin): p.error('--ip and --pin must be supplied together')
    if a.pin:
        a.pin = re.sub(r'[:\s]', '', a.pin).lower()
        if not re.fullmatch('[0-9a-f]{64}', a.pin): p.error('invalid SHA256 pin')
        try: a.ip = str(ipaddress.IPv4Address(a.ip))
        except ValueError: p.error('invalid logical IPv4 address')
    return probe(a.port, a.ip, a.pin)


if __name__ == '__main__':
    sys.exit(main())
