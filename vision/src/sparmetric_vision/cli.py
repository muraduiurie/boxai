"""Command-line entry point for the vision pipeline."""

import argparse
from collections.abc import Sequence

from sparmetric_vision import PIPELINE_VERSION, __version__


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="sparmetric-vision",
        description="Turn session video into per-member metrics.",
    )
    parser.add_argument(
        "--version",
        action="version",
        version=f"sparmetric-vision {__version__} (pipeline {PIPELINE_VERSION})",
    )
    parser.add_subparsers(dest="command", metavar="<stage>")
    return parser


def main(argv: Sequence[str] | None = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    if args.command is None:
        parser.print_help()
    return 0
