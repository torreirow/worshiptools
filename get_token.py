#!/usr/bin/env python3
"""
Open een browser zodat je kunt inloggen op WorshipTools.
Na inloggen wordt de weAuthToken automatisch opgeslagen in token.txt.

Gebruik:
    python get_token.py
"""

import asyncio
import os
import ssl
import sys
from playwright.async_api import async_playwright

PLANNING_URL = 'https://planning.worshiptools.com/app/'
TOKEN_FILE = 'token.txt'


def ssl_context():
    """SSL-context met een CA-bundel die ook op NixOS werkt.

    Op NixOS ontbreekt vaak /etc/ssl/cert.pem, waardoor urllib geen
    vertrouwde certs vindt. We pakken dan de certifi-bundel of de
    NixOS-bundel, en zetten SSL_CERT_FILE zodat eventuele andere
    libraries dezelfde bundel gebruiken.
    """
    candidates = []
    try:
        import certifi
        candidates.append(certifi.where())
    except ImportError:
        pass
    candidates.append('/etc/ssl/certs/ca-certificates.crt')
    candidates.append('/etc/ssl/cert.pem')

    for path in candidates:
        if os.path.exists(path):
            os.environ.setdefault('SSL_CERT_FILE', path)
            return ssl.create_default_context(cafile=path)

    return ssl.create_default_context()


async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(
            headless=False,
            args=['--no-sandbox'],
            executable_path='/home/wtoorren/.nix-profile/bin/chromium',
        )
        context = await browser.new_context()
        page = await context.new_page()

        print("Browser geopend. Log in op WorshipTools...")
        await page.goto('https://planning.worshiptools.com/app', wait_until='domcontentloaded')

        # Wacht tot de weAuthToken cookie verschijnt (max 3 minuten)
        token = None
        for _ in range(180):
            cookies = await context.cookies('https://planning.worshiptools.com')
            match = next((c for c in cookies if c['name'] == 'weAuthToken'), None)
            if match:
                token = match['value']
                break
            await asyncio.sleep(1)

        if not token:
            print("Timeout: geen token gevonden na 3 minuten.")
            await browser.close()
            sys.exit(1)

        with open(TOKEN_FILE, 'w') as f:
            f.write(token)

        await context.storage_state(path='auth_state.json')
        print(f"Token opgeslagen in {TOKEN_FILE} (browser state in auth_state.json)")

        # Toon de organizations zodat je kunt checken welke je wilt
        import urllib.request, json
        headers = {'Authorization': f'Bearer {token}', 'Accept': 'application/json'}
        req = urllib.request.Request('https://api.worship.tools/v1/account', headers=headers)
        with urllib.request.urlopen(req, timeout=10, context=ssl_context()) as r:
            accounts = json.loads(r.read().decode())

        print("\nJouw organizations:")
        for a in accounts:
            print(f"  {a['id']}  {a['name']}")

        await browser.close()


asyncio.run(main())
