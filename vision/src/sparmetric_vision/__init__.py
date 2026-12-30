"""SparMetric vision pipeline.

Stages (ingest, sync, track, pose, identify, fuse, actions, metrics) are added
from phase V1. Each stage reads the previous stage's output and writes its own,
following the schemas in the repository's ``schemas/`` directory.
"""

__version__ = "0.1.0"

# Bumped whenever a change can alter metric values. Metrics produced by
# different pipeline versions must not be compared without re-processing.
PIPELINE_VERSION = "0"
