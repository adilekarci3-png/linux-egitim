from rest_framework import serializers
from .models import CommandRun

class CommandRunSerializer(serializers.ModelSerializer):
    class Meta:
        model  = CommandRun
        fields = "__all__"
        read_only_fields = ("status","stdout","stderr","exit_code","duration_ms","created_at","updated_at")
