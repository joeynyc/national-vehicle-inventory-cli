# Python Prototype

This directory contains the original Python/Typer prototype. It is preserved as
a reference implementation for domain behavior and tests.

The production CLI now lives at the repository root as a CLI Printing Press
generated Go/Cobra CLI with an MCP server.

To run the prototype manually:

```bash
python3 -m venv .venv
source .venv/bin/activate
pip install -e ".[dev]"
python -m pytest -q
```
