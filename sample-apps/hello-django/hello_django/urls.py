from django.urls import path

from app import views

urlpatterns = [
    path("healthz", views.healthz),
    path("resources", views.resources),
    path("", views.index),
    path("events", views.events),
]
