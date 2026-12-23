"""Run from the project root after building both binaries and web assets."""
import subprocess, signal, time, os, tempfile, pathlib
from playwright.sync_api import sync_playwright, expect
root=pathlib.Path.cwd()
with tempfile.TemporaryDirectory() as tmp:
    (pathlib.Path(tmp)/'bin').symlink_to(root/'bin')
    cluster=subprocess.Popen(['python3',root/'scripts/cluster.py'],cwd=tmp)
    console=subprocess.Popen(['bin/console'])
    try:
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.getenv('CHROMIUM') or None)
            page=browser.new_page(viewport={'width':1280,'height':880})
            page.set_default_timeout(8000)
            page.on("dialog",lambda dialog:dialog.accept())
            page.goto('http://127.0.0.1:8080')
            def click(name):
                page.get_by_role("button",name=name,exact=True).click()
            expect(page.locator('.leader')).to_have_count(1)
            page.wait_for_timeout(1200)
            click('Explorer')
            page.fill('#key','arm');page.fill('#value','ready');click('SET')
            expect(page.locator('pre')).to_contain_text('true')
            click('Overview')
            page.wait_for_function("parseFloat(document.querySelectorAll('.stats b')[1].innerText)>0")
            page.locator('tr:has(.leader) button').click()
            expect(page.locator('.offline')).to_have_count(1)
            expect(page.locator('.leader')).to_have_count(1)
            click('Explorer');click('GET')
            expect(page.locator('pre')).to_contain_text('ready')
            click('Overview');click('Rejoin')
            expect(page.locator('.offline')).to_have_count(0)
            expect(page.locator('.leader')).to_have_count(1)
            click('Benchmarks');expect(page.locator('article')).to_have_count(3)
            click('Overview')
            assert "NaN" not in page.locator("body").inner_text()
            for w in [1280,390]:
                page.set_viewport_size({'width':w,'height':880})
                assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
                if os.getenv('UI_SHOT'):page.screenshot(path=os.environ['UI_SHOT']+str(w)+'.png',full_page=True)
            browser.close()
            print("PASS console write, failover, read, rejoin, reports and two viewport widths")
    finally:
        console.terminate();console.wait()
        cluster.send_signal(signal.SIGINT);cluster.wait(timeout=8)
