class PorterError(Exception):
    """Something that did not work, in words fit to be shown. Programs go by `code`."""

    def __init__(self, code="ai_failed", message="", fix="", said="", **_):
        super().__init__(" ".join(x for x in (message, fix) if x) or code)
        self.code, self.message, self.fix, self.said = code, message, fix, said
