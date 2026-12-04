"""A Greek last name's feminine form.

names-cy.py and names-gr.py both write their feminine names through `feminine`, so one rule gives the forms of `el_CY` and
`el_GR`. It stops the import at an ending in `ς` it has no rule for, so no wrong form ships unseen.
"""
import sys

BOTH = "ους"
ENDINGS = (("όπουλος", "οπούλου"), ("ιδης", "ιδου"), ("ίδης", "ίδου"), ("ΐδης", "ΐδου"), ("αδης", "αδου"), ("άδης", "άδου"), ("ος", "ου"), ("ός", "ού"), ("ης", "η"), ("ής", "ή"), ("ας", "α"), ("άς", "ά"))


def feminine(name: str) -> str:
	"""The form a woman bears: the name itself where it doesn't end in `ς`, or ends in `ους`; exits on an ending in `ς` it has no rule for."""
	if not name.endswith("ς") or name.endswith(BOTH):
		return name
	for man, woman in ENDINGS:
		if name.endswith(man):
			return name[: -len(man)] + woman
	sys.exit(f"last names: no feminine form is known for {name}")
