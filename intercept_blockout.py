#!/usr/bin/env python3
"""
Intercept het network request dat WorshipTools maakt bij het toevoegen van een blockout-datum.

Gebruik:
    python intercept_blockout.py

Stappen:
    1. Browser opent op de WorshipTools planning webapp
    2. Ga naar een teamlid en voeg een blockout-datum toe
    3. Dit script print de exacte API-aanroep (URL, methode, body)
    4. Druk Ctrl+C om te stoppen
"""

import asyncio
import json
import sys
from playwright.async_api import async_playwright

PLANNING_URL = 'https://planning.worshiptools.com/app/'
TOKEN_FILE = 'token.txt'


async def main():
    token = None
    try:
        token = open(TOKEN_FILE).read().strip()
    except FileNotFoundError:
        pass

    async with async_playwright() as p:
        browser = await p.chromium.launch(
            headless=False,
            args=['--no-sandbox'],
            executable_path='/home/wtoorren/.nix-profile/bin/chromium',
        )
        context = await browser.new_context()

        # Laad opgeslagen token als cookie zodat je niet opnieuw hoeft in te loggen
        if token:
            await context.add_cookies([{
                'name': 'weAuthToken',
                'value': token,
                'domain': 'planning.worshiptools.com',
                'path': '/',
            }])

        page = await context.new_page()

        async def on_request(request):
            url = request.url
            if 'api.worship.tools' not in url:
                return
            method = request.method
            if method in ('OPTIONS', 'GET'):
                return
            body = request.post_data
            headers = request.headers
            print(f'\n--- {method} {url}')
            relevant = {k: v for k, v in headers.items()
                        if k.lower() not in ('accept', 'accept-language', 'accept-encoding',
                                             'content-length', 'connection', 'sec-fetch-dest',
                                             'sec-fetch-mode', 'sec-fetch-site', 'origin',
                                             'referer', 'user-agent', 'sec-ch-ua',
                                             'sec-ch-ua-mobile', 'sec-ch-ua-platform')}
            for k, v in relevant.items():
                print(f'  {k}: {v}')
            if body:
                try:
                    parsed = json.loads(body)
                    print(json.dumps(parsed, indent=2))
                except Exception:
                    print(body)

        async def on_response(response):
            url = response.url
            if 'api.worship.tools' not in url:
                return
            if response.request.method in ('OPTIONS', 'GET'):
                return
            try:
                body = await response.text()
                print(f'→ {response.status} {body[:300]}')
            except Exception:
                print(f'→ {response.status} (geen body)')

        page.on('request', on_request)
        page.on('response', on_response)

        print("Browser geopend. Ga naar een teamlid en voeg een blockout-datum toe.")
        print("Alle non-GET API-calls worden hier getoond. Druk Ctrl+C om te stoppen.\n")

        await page.goto(PLANNING_URL, wait_until='domcontentloaded')

        try:
            await asyncio.sleep(600)
        except asyncio.CancelledError:
            pass

        await browser.close()


try:
    asyncio.run(main())
except KeyboardInterrupt:
    print("\nGestopt.")
