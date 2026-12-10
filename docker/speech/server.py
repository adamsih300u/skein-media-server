"""Skein's speech engine service (ADR 0027).

GET  /healthz     200 when the service is up.
POST /transcribe  Body: 16 kHz mono signed 16-bit audio. Answers one JSON
                  object per line: {"s", "e", "w", "p"} for each word (times in
                  milliseconds), then {"done": true} or {"error": "..."}.
"""

import json
import os
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import numpy as np
from faster_whisper import WhisperModel

MODEL = os.environ.get("SPEECH_MODEL", "medium.en")
MAX_AUTO_THREADS = 16  # more threads than this stop speeding up the model


def usable_cpus() -> int:
    """CPUs this container may use: the affinity mask, cut to a cgroup quota if one is set."""
    cpus = len(os.sched_getaffinity(0))
    try:
        quota, period = open("/sys/fs/cgroup/cpu.max").read().split()
        if quota != "max":
            cpus = min(cpus, max(1, int(quota) // int(period)))
    except (OSError, ValueError):
        pass  # no cgroup v2 limit
    return cpus


def thread_count() -> int:
    """SPEECH_THREADS when set. Otherwise every usable CPU but one, which the worker keeps.

    Speech stops when a transcode starts (ADR 0049), so it may use the idle cores.
    """
    value = os.environ.get("SPEECH_THREADS", "").strip()
    if value.isdigit() and int(value) > 0:
        return int(value)
    return max(1, min(usable_cpus() - 1, MAX_AUTO_THREADS))


THREADS = thread_count()
PORT = int(os.environ.get("SPEECH_PORT", "8000"))
MAX_BYTES = 16000 * 2 * 60 * 60 * 6  # six hours of audio

_busy = threading.Lock()
_model: WhisperModel | None = None


def model() -> WhisperModel:
    """Loads the model on first use; the first run downloads it."""
    global _model
    if _model is None:
        _model = WhisperModel(MODEL, device="cpu", compute_type="int8", cpu_threads=THREADS, download_root="/models")
    return _model


class Handler(BaseHTTPRequestHandler):
    def log_request(self, code: int | str = "-", size: int | str = "-") -> None:
        if self.path != "/healthz":  # asked every few seconds
            super().log_request(code, size)

    def do_GET(self) -> None:
        self.send_response(200 if self.path == "/healthz" else 404)
        self.end_headers()

    def do_POST(self) -> None:
        length = int(self.headers.get("Content-Length", "0"))
        if self.path != "/transcribe" or not 0 < length <= MAX_BYTES or length % 2:
            self.send_error(400)
            return
        body = self.rfile.read(length)
        self.send_response(200)
        self.send_header("Content-Type", "application/x-ndjson")
        self.end_headers()
        with _busy:
            try:
                self._transcribe(body)
            except (BrokenPipeError, ConnectionResetError):
                pass  # Skein cancelled the job
            except Exception as err:  # reported to the admin as the job's error
                self._line({"error": f"{type(err).__name__}: {err}"})

    def _transcribe(self, body: bytes) -> None:
        audio = np.frombuffer(body, np.int16).astype(np.float32) / 32768
        segments, _ = model().transcribe(
            audio, language="en", word_timestamps=True, beam_size=5, condition_on_previous_text=False
        )
        for segment in segments:
            for word in segment.words or []:
                self._line(
                    {"s": int(word.start * 1000), "e": int(word.end * 1000), "w": word.word.strip(), "p": round(float(word.probability), 3)}
                )
        self._line({"done": True})

    def _line(self, value: dict[str, object]) -> None:
        self.wfile.write(json.dumps(value).encode() + b"\n")
        self.wfile.flush()


if __name__ == "__main__":
    ThreadingHTTPServer(("0.0.0.0", PORT), Handler).serve_forever()
