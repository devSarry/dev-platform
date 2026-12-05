import time

from django.core.management.base import BaseCommand


class Command(BaseCommand):
    help = "Print a short report (sample pre-deploy/job command)."

    def handle(self, *args, **options):
        self.stdout.write("report: start")
        time.sleep(2)
        self.stdout.write("report: done")
