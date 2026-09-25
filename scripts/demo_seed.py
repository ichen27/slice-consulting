#!/usr/bin/env python3
"""Initialize the dev identity, then seed only missing files in the demo data root."""
import pathlib
import sys
import time
import urllib.error
import urllib.request

base_url, data_arg = sys.argv[1:]
data = pathlib.Path(data_arg).resolve()
expected = pathlib.Path(__file__).resolve().parents[1] / '.demo' / 'data'
if data != expected:
    sys.exit('Refusing to seed outside this checkout .demo/data directory')
for attempt in range(100):
    try:
        with urllib.request.urlopen(base_url + '/api/health', timeout=1):
            break
    except (OSError, urllib.error.URLError):
        time.sleep(0.1)
else:
    sys.exit('Demo server did not become healthy; inspect .demo/server.log')

# Disable redirects so the ephemeral token never needs to be printed or saved.
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None

try:
    urllib.request.build_opener(NoRedirect).open(base_url + '/api/auth/dev-login')
except urllib.error.HTTPError as response:
    if response.code not in (302, 303, 307):
        raise

source = pathlib.Path(__file__).resolve().parents[1] / 'examples' / 'knowledge'
count = 0
for root in ('spaces/engineering/notes',):
    for note in sorted(source.rglob('*.md')):
        target = data / root / note.relative_to(source)
        target.parent.mkdir(parents=True, exist_ok=True)
        try:
            with target.open('x', encoding='utf-8') as out:
                out.write(note.read_text(encoding='utf-8'))
            count += 1
        except FileExistsError:
            pass
print(f'Seeded {count} new synthetic document copies; existing files preserved.')
