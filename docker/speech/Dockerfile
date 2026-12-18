# The language filter's speech engine (ADR 0027). Optional: only servers that
# use the filter run it. The model downloads into /models on the first job.
FROM python:3.15-slim@sha256:b70a7fb3e60ceaf202ec9643be7d05cfddd334840ec58c54cda64242d743e41d
COPY requirements.txt /app/
RUN pip install --no-cache-dir -r /app/requirements.txt \
 && useradd -M -u 1000 speech \
 && mkdir -p /models && chown speech /models
COPY server.py /app/
ENV PYTHONUNBUFFERED=1 HOME=/tmp
USER speech
VOLUME ["/models"]
EXPOSE 8000
HEALTHCHECK --interval=30s --timeout=3s CMD python -c "import urllib.request;urllib.request.urlopen('http://127.0.0.1:8000/healthz')"
CMD ["python", "/app/server.py"]
