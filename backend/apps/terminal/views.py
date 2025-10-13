import json, os
import redis as redis_py
from django.shortcuts import get_object_or_404
from rest_framework import status, views
from rest_framework.response import Response
from .models import CommandRun
from .serializers import CommandRunSerializer

REDIS_URL        = os.getenv("REDIS_URL", "redis://redis:6379/0")
SHELL_QUEUE_KEY  = os.getenv("SH_QUEUE_KEY", "sandbox:sh")
SHELL_RESULT_PRE = os.getenv("SH_RESULT_PREFIX", "sandbox:sh:result:")

r = redis_py.from_url(REDIS_URL)

class RunShellCommandView(views.APIView):
    def post(self, request):
        cmd = (request.data.get("command") or "").strip()
        timeout_ms = int(request.data.get("timeout_ms") or 4000)

        if not cmd:
            return Response({"detail": "command boş"}, status=400)

        # kayıt
        run = CommandRun.objects.create(command=cmd, status="queued")

        # kuyruğa job
        job = {"id": str(run.id), "lang": "sh", "cmd": cmd, "timeout_ms": timeout_ms}
        r.lpush(SHELL_QUEUE_KEY, json.dumps(job))

        return Response({"id": run.id}, status=201)

class GetShellResultView(views.APIView):
    def get(self, request, pk: int):
        run = get_object_or_404(CommandRun, pk=pk)
        # Redis'te sonuç var mı?
        key = f"{SHELL_RESULT_PRE}{run.id}"
        if r.exists(key):
            data = {k.decode(): v.decode() for k, v in r.hgetall(key).items()}
            # DB'yi güncelle
            run.status      = data.get("status", run.status)
            run.stdout      = data.get("stdout", "")
            run.stderr      = data.get("stderr", "")
            run.duration_ms = int(data.get("duration", "0") or 0)
            # exit_code opsiyonel
            try: run.exit_code = int(data.get("exit_code", "0"))
            except: pass
            run.save(update_fields=["status","stdout","stderr","duration_ms","exit_code","updated_at"])

        return Response(CommandRunSerializer(run).data, status=200)
