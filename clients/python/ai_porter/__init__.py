"""Let your app use the AI its person already has.

    import ai_porter

    ai = ai_porter.connect(app="Notes")
    print(ai.ask("Say hello"))

The whole of it is plain HTTP, written down in spec/README.md. For the server of a website see ai_porter.site.
"""

from .errors import PorterError
from .local import AI, Answer, Talk, connect

__all__ = ["AI", "Answer", "PorterError", "Talk", "connect"]
