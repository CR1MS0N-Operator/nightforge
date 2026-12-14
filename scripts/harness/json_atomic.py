"""Atomic JSON writes for harness pipeline outputs."""

import json
import os
import tempfile


def write_json_atomic(path, value):
    """Write value as JSON atomically with owner-only permissions."""
    directory = os.path.dirname(path)
    fd, tmp = tempfile.mkstemp(prefix=".json-", dir=directory, text=True)
    try:
        os.fchmod(fd, 0o600)
        with os.fdopen(fd, "w") as handle:
            json.dump(value, handle, indent=2)
            handle.write("\n")
            handle.flush()
            os.fsync(handle.fileno())
        os.replace(tmp, path)
    except BaseException:
        try:
            os.unlink(tmp)
        except FileNotFoundError:
            pass
        raise
