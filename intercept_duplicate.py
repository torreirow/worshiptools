import asyncio
import json
from playwright.async_api import async_playwright

TOKEN = 'eyJ0eXAiOiJKV1QiLCJhbGciOiJSUzI1NiJ9.eyJhdWQiOiJ3ZVBsYW5uaW5nIiwianRpIjoiODMyM2U5MDYwMzI5NzY0NmNhZjIwNmIwNTJlM2E4NzJhNGZmZmI1MmE2ZWFhZDMzZDM2ZmU1YTc3MjE5NDc3M2U4NGQ4ZmJkNDk4ODhlMjgiLCJpYXQiOjE3Nzg1MDEyODcuNzc1MTExLCJuYmYiOjE3Nzg1MDEyODcuNzc1MTE0LCJleHAiOjE3Nzg1MDQ4ODcuNjg0OTQ2LCJzdWIiOiJiZmFkMDAxNC1hMjIxLTQyNmUtYjcwYS03NDllZTNkMzBjNWIiLCJzY29wZXMiOlsidXNlci5pbmZvLnJlYWQiLCJ1c2VyLmluZm8ud3JpdGUiLCJhY2NvdW50LmluZm8ucmVhZCIsImFjY291bnQuaW5mby53cml0ZSIsImFjY291bnQuZGF0YS5yZWFkIiwiYWNjb3VudC5kYXRhLndyaXRlIiwiYWNjb3VudC5hZGRvbi5yZWFkIiwiYWNjb3VudC5pbnRlZ3JhdGlvbi53cml0ZSIsIm9yZy5pbmZvLnJlYWQiLCJvcmcuaW50ZWdyYXRpb24ucmVhZCIsIm9yZy5pbnRlZ3JhdGlvbi53cml0ZSIsIm9yZy5wZXJtaXNzaW9uLnJlYWQiLCJvcmcucGVybWlzc2lvbi53cml0ZSIsImFjY291bnQucmVhbHRpbWUuc3Vic2NyaWJlIl19.Yd5fzKoKS9EluAIdv3zDUSbug-kayVjq87OUT_yxd_Npe6ObO5KrUIC0S92aLs_e9UM2mZWyRhxpqYlKlWNNSmcK3L0nyBTLb2beopE8PBOpaXxTyDi1u5IcgOKnncAKO2jbjSmdXXkCQ_KwXIrXtxg3iR18AE_VbGJHhSVH7SjXS5MoR97ukFal7Lxbcsn8oJ8WF6_tHVKh9oI5JNYzZEuY2sjryBL2mW-WeSwMsVpNrQf8sYCjgDj18DXFeZ2zPA2uv5DDQ4vNjT9ZZwhOMTBhoIVZ5ey7O7AqRM9AUhCa71FZZvvG9iPtuT-zBlO46IaO_zby5HtZnNqpX_XQzA'
ACCOUNT = '1de6ec12-1992-4229-9f0b-198be4e62d22'
SERVICE_ID = '7ce06886-72e1-460a-ae1c-714ec76c76a2'  # Jun 28
SERVICE_URL = f'https://planning.worshiptools.com/app/account/{ACCOUNT}/service/{SERVICE_ID}'

captured = []

async def main():
    async with async_playwright() as p:
        browser = await p.chromium.launch(headless=False, args=['--no-sandbox'])
        context = await browser.new_context()

        await context.add_cookies([{
            'name': 'weAuthToken',
            'value': TOKEN,
            'url': 'https://planning.worshiptools.com/',
        }])

        # Intercept all non-GET requests
        async def on_request(request):
            if request.method in ('POST', 'PUT', 'PATCH'):
                try:
                    body = request.post_data
                except:
                    body = None
                captured.append({
                    'method': request.method,
                    'url': request.url,
                    'body': body,
                    'headers': dict(request.headers),
                })
                print(f"\n>>> {request.method} {request.url}")
                if body:
                    print(f"    Body: {body[:500]}")

        page = await context.new_page()
        page.on('request', on_request)

        print(f"Navigating to Jun 28 service...")
        await page.goto(SERVICE_URL, wait_until='networkidle', timeout=30000)
        print("Page loaded. Looking for duplicate/copy button...")

        # Try to find and click the options/kebab menu
        await page.screenshot(path='/tmp/service_page.png')
        print("Screenshot saved to /tmp/service_page.png")

        # Look for a menu button (⋮ or "more" or "duplicate")
        # Try common selectors
        for selector in [
            'button[title*="uplicate"]', 'button[aria-label*="uplicate"]',
            'button[title*="opy"]', '[class*="kebab"]', '[class*="more"]',
            'button[title*="enu"]', '.v-btn--icon',
        ]:
            els = await page.query_selector_all(selector)
            if els:
                print(f"Found {len(els)} elements matching: {selector}")

        # Wait for user to interact or timeout
        print("\n*** Klik nu op Duplicate in het browservenster. Je hebt 60 seconden. ***")
        await asyncio.sleep(60)

        print(f"\n=== Captured {len(captured)} write requests ===")
        for r in captured:
            print(f"\n{r['method']} {r['url']}")
            if r['body']:
                try:
                    parsed = json.loads(r['body'])
                    print(json.dumps(parsed, indent=2)[:1000])
                except:
                    print(r['body'][:500])

        await browser.close()

asyncio.run(main())
