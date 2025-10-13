from django.db import models

class CommandRun(models.Model):
    STATUS_CHOICES = [
        ("queued", "Queued"),
        ("ok", "OK"),
        ("runtime_error", "Runtime Error"),
        ("timeout", "Timeout"),
        ("blocked", "Blocked"),
    ]
    command     = models.TextField()
    status      = models.CharField(max_length=20, choices=STATUS_CHOICES, default="queued")
    stdout      = models.TextField(blank=True, default="")
    stderr      = models.TextField(blank=True, default="")
    exit_code   = models.IntegerField(null=True, blank=True)
    duration_ms = models.IntegerField(null=True, blank=True)
    created_at  = models.DateTimeField(auto_now_add=True)
    updated_at  = models.DateTimeField(auto_now=True)

    def __str__(self):
        return f"[{self.status}] {self.command[:60]}"
