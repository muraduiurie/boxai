import pytest

from sparmetric_vision import PIPELINE_VERSION, __version__
from sparmetric_vision.cli import main


def test_no_arguments_prints_help(capsys: pytest.CaptureFixture[str]) -> None:
    assert main([]) == 0
    assert "sparmetric-vision" in capsys.readouterr().out


def test_version_reports_package_and_pipeline(capsys: pytest.CaptureFixture[str]) -> None:
    with pytest.raises(SystemExit) as excinfo:
        main(["--version"])
    assert excinfo.value.code == 0
    out = capsys.readouterr().out
    assert __version__ in out
    assert f"pipeline {PIPELINE_VERSION}" in out
