from django.urls import path
from .views import RunShellCommandView, GetShellResultView

urlpatterns = [
    path("run", RunShellCommandView.as_view()),
    path("<int:pk>", GetShellResultView.as_view()),
]
