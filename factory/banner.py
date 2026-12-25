"""Warm ASCII logo and a small picture of the closed loop."""
from __future__ import annotations

LOGO = r"""
                    \   |   /
                     .-'-.
                 ---(  *  )---        good morning from the
                     '-.-'            boat factory
                    /   |   \
            |
            |\
            | \
            |  \
            |   \
     _______|____\___
     \   boat factory  /
      \_______________/
   ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~ ~
  ~  ~  ~  ~  ~  ~  ~  ~  ~  ~
"""

LOOP = r"""
   +------------------+      +------------------+      +------------------+
   | inference Boat   |      | compute Boat     |      | promotion gate   |
   | writes a small   | ---> | noEnv: runs the  | ---> | held until a     |
   | Python program   |      | program, checks  |      | person says OK   |
   +------------------+      | the answer       |      +------------------+
                             +------------------+
"""


def banner() -> str:
    return LOGO.strip("\n") + "\n" + LOOP
