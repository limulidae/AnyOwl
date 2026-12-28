"""Let your app use the AI its person already has.

    import anyowl

    ai = anyowl.connect(app="Notes")
    print(ai.ask("Say hello"))

The whole of it is plain HTTP, written down in spec/README.md. For the server of a website see anyowl.site.
"""

from .errors import OwlError
from .local import AI, Answer, Talk, connect

__all__ = ["AI", "Answer", "OwlError", "Talk", "connect"]
