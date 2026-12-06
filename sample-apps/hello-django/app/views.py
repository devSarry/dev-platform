import json
import logging
import os
import smtplib
import urllib.error
import urllib.parse
import urllib.request

import psycopg
import redis
from django.http import JsonResponse
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_POST

logger = logging.getLogger("hello_django")

NOT_CONFIGURED = "not configured"


def healthz(request):
    return JsonResponse({"status": "ok"})


def index(request):
    return JsonResponse(
        {
            "app": "hello-django",
            "tenant": os.environ.get("PLATFORM_TENANT", "local"),
            "env": os.environ.get("PLATFORM_ENV", "local"),
            "message": os.environ.get("GREETING", "hello"),
        }
    )


def resources(request):
    return JsonResponse(
        {
            "database": check_database(),
            "cache": check_cache(),
            "bucket": check_bucket(),
            "email": check_email(),
        }
    )


@csrf_exempt
@require_POST
def events(request):
    content_type = request.headers.get("ce-type")
    event_id = request.headers.get("ce-id")
    source = request.headers.get("ce-source")

    if content_type is None and (request.content_type or "").startswith("application/cloudevents+json"):
        try:
            payload = json.loads(request.body or b"{}")
        except json.JSONDecodeError:
            payload = {}
        content_type = payload.get("type")
        event_id = payload.get("id")
        source = payload.get("source")

    logger.info("cloud event type=%s id=%s source=%s", content_type, event_id, source)
    return JsonResponse({"accepted": True}, status=202)


def check_database():
    url = os.environ.get("DATABASE_URL")
    if not url:
        return NOT_CONFIGURED

    try:
        with psycopg.connect(url, connect_timeout=5) as connection:
            with connection.cursor() as cursor:
                cursor.execute("SELECT 1")
                cursor.fetchone()
    except Exception as error:  # noqa: BLE001 - report connectivity, never raise
        return failure(error)

    return "ok"


def check_cache():
    url = os.environ.get("REDIS_URL")
    if not url:
        return NOT_CONFIGURED

    prefix = os.environ.get("CACHE_PREFIX", "")
    key = f"{prefix}resources-check"
    try:
        client = redis.from_url(url, socket_connect_timeout=5, socket_timeout=5)
        try:
            client.set(key, b"ok", ex=30)
            value = client.get(key)
            client.delete(key)
        finally:
            client.close()
    except Exception as error:  # noqa: BLE001
        return failure(error)

    return "ok" if value == b"ok" else "error: unexpected cache value"


def check_bucket():
    host = os.environ.get("STORAGE_EMULATOR_HOST")
    bucket = os.environ.get("STORAGE_BUCKET")
    if not host or not bucket:
        return NOT_CONFIGURED

    if not host.startswith(("http://", "https://")):
        host = "http://" + host
    base = host.rstrip("/") + "/storage/v1/b/" + urllib.parse.quote(bucket, safe="") + "/o"
    upload = (
        host.rstrip("/")
        + "/upload/storage/v1/b/"
        + urllib.parse.quote(bucket, safe="")
        + "/o?uploadType=media&name="
        + urllib.parse.quote("healthcheck/object.txt", safe="")
    )

    try:
        request = urllib.request.Request(upload, data=b"ok", method="POST")
        request.add_header("Content-Type", "text/plain")
        with urllib.request.urlopen(request, timeout=5) as response:
            response.read()

        with urllib.request.urlopen(base + "/" + urllib.parse.quote("healthcheck/object.txt", safe="") + "?alt=media", timeout=5) as response:
            if response.read() != b"ok":
                return "error: unexpected bucket value"

        delete = urllib.request.Request(
            base + "/" + urllib.parse.quote("healthcheck/object.txt", safe=""),
            method="DELETE",
        )
        with urllib.request.urlopen(delete, timeout=5) as response:
            response.read()
    except Exception as error:  # noqa: BLE001
        return failure(error)

    return "ok"


def check_email():
    host = os.environ.get("MAIL_HOST")
    port = os.environ.get("MAIL_PORT")
    if not host or not port:
        return NOT_CONFIGURED

    sender = os.environ.get("MAIL_FROM_ADDRESS", "hello@dev.local")
    message = (
        "From: " + sender + "\r\n"
        "To: check@dev.local\r\n"
        "Subject: Platform resource check\r\n"
        "Content-Type: text/plain; charset=utf-8\r\n"
        "\r\n"
        "This is a connectivity check from the developer platform.\r\n"
    )

    try:
        with smtplib.SMTP(host, int(port), timeout=5) as smtp:
            smtp.sendmail(sender, ["check@dev.local"], message)
    except Exception as error:  # noqa: BLE001
        return failure(error)

    return "ok"


def failure(error):
    return "error: " + type(error).__name__ + ": " + str(error)[:200]
