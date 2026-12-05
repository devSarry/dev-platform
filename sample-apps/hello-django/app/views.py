import json
import logging
import os

from django.http import JsonResponse
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_POST

logger = logging.getLogger("hello_django")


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
