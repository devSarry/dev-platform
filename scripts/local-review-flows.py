"""Portal review run: deploy, resources, commands, cluster settings, alerts, pages.

Usage: python3 -I scripts/local-review-flows.py (control plane on :8000; REVIEW_IMAGE
overrides the hello-django image that has the /resources endpoint)."""
import html
import http.cookiejar
import json
import os
import re
import subprocess
import sys
import time
import urllib.parse
import urllib.request

BASE = "http://localhost:8000"
T, A, E = "sandbox", "review", "dev"
ENV = f"/tenants/{T}/apps/{A}/envs/{E}"
IMAGE = os.environ.get("REVIEW_IMAGE", "localhost:5001/sample/hello-django:r3res1")
results = []


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def client():
    jar = http.cookiejar.CookieJar()
    opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar), NoRedirect)
    return jar, opener


def call(session, method, path, body=None):
    jar, opener = session
    token = next((urllib.parse.unquote(c.value) for c in jar if c.name == "XSRF-TOKEN"), "")
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    req.add_header("Accept", "application/json")
    req.add_header("X-Requested-With", "XMLHttpRequest")
    req.add_header("X-XSRF-TOKEN", token)
    if data:
        req.add_header("Content-Type", "application/json")
    try:
        resp = opener.open(req)
        return resp.status, resp.read().decode()
    except urllib.error.HTTPError as err:
        return err.code, err.read().decode()


def page(session, path):
    jar, opener = session
    try:
        body = opener.open(BASE + path).read().decode()
    except urllib.error.HTTPError as err:
        return err.code, {}
    m = re.search(r'<script data-page="app" type="application/json">(.*?)</script>', body, re.S)
    return 200, json.loads(m.group(1))["props"] if m else {}


def login(identity):
    session = client()
    session[1].open(BASE + "/login")
    code, _ = call(session, "POST", "/login", {"id": identity})
    assert code in (302, 303, 409), f"login {identity}: {code}"
    return session


def check(name, ok, detail=""):
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + (f" — {detail}" if detail else ""), flush=True)


def wait(desc, fn, timeout=300, every=5):
    start = time.time()
    while time.time() - start < timeout:
        value = fn()
        if value:
            return value, round(time.time() - start)
        time.sleep(every)
    return None, round(time.time() - start)


def env_props(session):
    call(session, "POST", ENV + "/status")
    return page(session, ENV)[1]


def gateway(path):
    host = f"{A}.{T}-{A}-{E}.127.0.0.1.sslip.io"
    out = subprocess.run(["curl", "-s", "-m", "60", "-H", f"Host: {host}", f"http://127.0.0.1:8080{path}"],
                         capture_output=True, text=True)
    return out.stdout


alice, bob = login("dev-alice"), login("dev-bob")

code, _ = call(alice, "POST", f"/tenants/{T}/apps", {"name": "Review", "slug": A, "runtime": "python", "repository_url": ""})
check("create app (alice)", code in (302, 303), f"HTTP {code}")
code, body = call(alice, "PUT", f"/tenants/{T}/apps/{A}/settings", {
    "processes": [{"name": "web", "type": "web", "command": "", "port": 8080, "healthCheck": "/healthz", "cpu": "",
                   "memory": "", "minScale": 0, "maxScale": 0, "trigger_kind": "none", "trigger_value": ""}],
    "env": [{"key": "DJANGO_ALLOWED_HOSTS", "value": "*"}], "secrets": [], "database": ""})
check("app settings", code in (302, 303), f"HTTP {code} {body[:120]}")
code, _ = call(alice, "POST", f"/tenants/{T}/apps/{A}/envs", {"name": E, "deploy_trigger": "auto", "env": []})
check("create env dev", code in (302, 303), f"HTTP {code}")
time.sleep(20)

code, body = call(bob, "POST", ENV + "/deployments", {"image": IMAGE, "commit_message": "orchestrator review", "branch": "main"})
check("deploy as bob", code in (302, 303), f"HTTP {code} {body[:120]}")
props, secs = wait("live", lambda: (lambda p: p if p.get("environment", {}).get("status") == "ready" else None)(env_props(bob)), 360)
check("environment ready", props is not None, f"{secs}s")

code, body = call(alice, "POST", ENV + "/resources", {"kind": "database"})
check("attach database (alice)", code in (302, 303), f"HTTP {code} {body[:120]}")
code, body = call(alice, "POST", ENV + "/resources", {"kind": "cache"})
check("attach cache (alice)", code in (302, 303), f"HTTP {code} {body[:120]}")
code, _ = call(bob, "POST", ENV + "/resources", {"kind": "bucket"})
check("bob cannot attach (403)", code == 403, f"HTTP {code}")


def resources_ok():
    out = gateway("/resources")
    try:
        data = json.loads(out)
    except ValueError:
        return None
    return data if data.get("database") == "ok" and data.get("cache") == "ok" else None


data, secs = wait("resources", resources_ok, 420, 10)
check("app reaches database + cache through injected credentials", data is not None, f"{secs}s {data}")

code, body = call(bob, "POST", ENV + "/commands", {"command": "python manage.py migrate", "process": "web"})
check("run command as bob", code in (200, 201, 302, 303), f"HTTP {code}")


def command_done():
    props = page(bob, ENV + "/commands")[1]
    runs = props.get("runs") or props.get("commands") or []
    run = runs[0] if runs else None
    return run if run and run.get("status") in ("succeeded", "failed") else None


run, secs = wait("command", command_done, 300, 5)
check("migrate command succeeded against the attached database", bool(run) and run.get("exit_code") == 0,
      f"{secs}s status={run and run.get('status')} exit={run and run.get('exit_code')}")

code, body = call(bob, "PUT", ENV + "/settings/cluster", {"process": "web", "compute": "flex-512", "min": 0, "max": 2, "target": 0,
                                                          "scale_to_zero": True, "sleep_after_minutes": 2, "wake_up_interval_minutes": 0})
check("cluster settings update (bob, dev)", code in (302, 303), f"HTTP {code} {body[:160]}")


def pod_resources():
    out = subprocess.run(["kubectl", "--context", "kind-dev-platform", "get", "ksvc", A, "-n", f"{T}-{A}-{E}", "-o",
                          "jsonpath={.spec.template.spec.containers[0].resources.requests.memory}"], capture_output=True, text=True)
    return out.stdout if out.stdout == "512Mi" else None


mem, secs = wait("compute", pod_resources, 240, 10)
check("compute preset rendered into the Knative Service", mem == "512Mi", f"{secs}s requests.memory={mem}")

status, props = page(alice, f"/tenants/{T}/settings/alerts")
text = json.dumps(props)
check("database + cache health rules listed", "database_connections" in text or "Database connections" in text,
      "rules page mentions database rules" if "atabase" in text else "no database rules found")

for path in [f"/tenants/{T}", f"/tenants/{T}/resources", ENV, ENV + "/monitoring", ENV + "/monitoring/logs",
             ENV + "/monitoring/alerts", ENV + "/commands", ENV + "/settings/variables", ENV + "/manifests"]:
    status, _ = page(alice, path)
    check(f"page {path}", status == 200, f"HTTP {status}")

for kind_id in [r for r in (page(alice, ENV)[1].get("resources") or [])]:
    call(alice, "DELETE", f"{ENV}/resources/{kind_id['id']}")
detached, secs = wait("detach", lambda: not page(alice, ENV)[1].get("resources") or None, 240, 10)
check("detach all resources", bool(detached), f"{secs}s")
code, _ = call(alice, "DELETE", ENV)
check("delete env", code in (302, 303), f"HTTP {code}")
code, _ = call(alice, "DELETE", f"/tenants/{T}/apps/{A}")
check("delete app", code in (302, 303), f"HTTP {code}")

print("\nSUMMARY: %d passed, %d failed" % (sum(1 for r in results if r[1]), sum(1 for r in results if not r[1])))
sys.exit(0 if all(r[1] for r in results) else 1)
