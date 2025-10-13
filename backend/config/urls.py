from django.contrib import admin
from django.urls import path,include

def health(request):
    from django.http import HttpResponse
    return HttpResponse("ok")

urlpatterns = [
    path("admin/", admin.site.urls),
    path("health/", health),
    path("api/terminal/", include("apps.terminal.urls")),
]
