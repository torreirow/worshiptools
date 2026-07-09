#!/usr/bin/env python3
"""
Achtergrond-daemon die het WorshipTools token levend houdt.

Gebruik:
    python keep_token.py &

Start via de nix-dev shell-functie:
    wt-keepalive

De daemon stopt automatisch als de parent shell-PID verdwijnt.
"""

import asyncio
import base64
import json
import os
import subprocess
import sys
import time

TOKEN_FILE = 'token.txt'
AUTH_STATE_FILE = 'auth_state.json'
PLANNING_URL = 'https://planning.worshiptools.com/app/'
POLL_INTERVAL = 60       # seconden tussen checks
RETRY_INTERVAL = 20      # seconden tussen retries als refresh nodig maar mislukt
REFRESH_THRESHOLD = 900  # refresh als minder dan 15 min resterend


def token_seconds_remaining():
    try:
        raw = open(TOKEN_FILE).read().strip()
    except FileNotFoundError:
        return None
    parts = raw.split('.')
    if len(parts) != 3:
        return None
    payload_b64 = parts[1] + '=' * (-len(parts[1]) % 4)
    payload = json.loads(base64.urlsafe_b64decode(payload_b64))
    exp = payload.get('exp', 0)
    return max(0, exp - time.time())


def notify(message):
    subprocess.run(
        ['notify-send', '-u', 'critical', '-t', '0', 'WorshipTools', message],
        check=False
    )


async def silent_refresh():
    """Probeer headless een nieuw token op te halen via opgeslagen browser state.
    Geeft nieuw token terug of None bij mislukking."""
    if not os.path.exists(AUTH_STATE_FILE):
        return None

    from playwright.async_api import async_playwright

    try:
        async with async_playwright() as p:
            browser = await p.chromium.launch(
                headless=True,
                args=['--no-sandbox'],
                executable_path='/home/wtoorren/.nix-profile/bin/chromium',
            )
            context = await browser.new_context(storage_state=AUTH_STATE_FILE)
            page = await context.new_page()

            redirected_to_login = False

            def on_response(response):
                nonlocal redirected_to_login
                if 'auth.worshiptools.com/login' in response.url:
                    redirected_to_login = True

            page.on('response', on_response)

            await page.goto(PLANNING_URL, wait_until='networkidle', timeout=20000)
            await asyncio.sleep(2)

            if redirected_to_login:
                await browser.close()
                return None

            cookies = await context.cookies('https://planning.worshiptools.com')
            match = next((c for c in cookies if c['name'] == 'weAuthToken'), None)

            if match:
                await context.storage_state(path=AUTH_STATE_FILE)
                await browser.close()
                return match['value']

            await browser.close()
            return None

    except Exception as e:
        print(f"[keep_token] refresh fout: {e}", flush=True)
        return None


def main():
    shell_pid = os.getppid()
    print(f"[keep_token] gestart (PID {os.getpid()}, bewaakt shell PID {shell_pid})", flush=True)

    remaining = token_seconds_remaining()
    if remaining is None:
        print(f"[keep_token] {TOKEN_FILE} niet gevonden — stop.", flush=True)
        sys.exit(1)

    notified = False  # voorkom spam als refresh herhaaldelijk mislukt

    while True:
        # Controleer of de parent shell nog leeft
        try:
            os.kill(shell_pid, 0)
        except ProcessLookupError:
            notify("Token daemon gestopt")
            print("[keep_token] shell PID verdwenen — stop.", flush=True)
            sys.exit(0)

        remaining = token_seconds_remaining()
        if remaining is None:
            print(f"[keep_token] {TOKEN_FILE} verdwenen — stop.", flush=True)
            sys.exit(1)

        if remaining < REFRESH_THRESHOLD:
            mins = int(remaining // 60)
            print(f"[keep_token] token verloopt over ~{mins} min — refresh proberen...", flush=True)
            notified = False  # reset zodat nieuwe mislukking weer notificeert

            new_token = asyncio.run(silent_refresh())

            if new_token:
                with open(TOKEN_FILE, 'w') as f:
                    f.write(new_token)
                print("[keep_token] token vernieuwd.", flush=True)
                notified = False
                time.sleep(POLL_INTERVAL)
            else:
                if not notified:
                    mins_left = max(0, int(remaining // 60))
                    notify(f"Token verloopt over ~{mins_left} min\nRun: python get_token.py")
                    print("[keep_token] silent refresh mislukt — notificatie gestuurd.", flush=True)
                    notified = True
                time.sleep(RETRY_INTERVAL)
        else:
            time.sleep(POLL_INTERVAL)


if __name__ == '__main__':
    main()
