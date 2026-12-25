Boat factory is your low-maintenance, affordable BFF

# Theory

## What we offer

A factory where one Boat can write a program, separate compute Boats check it, and a person decides whether it moves forward.

A **Boat** is a cloud Linux machine. A **compute+inference** Boat may run a model, so it can write a program. A **compute** Boat has no model credentials. It only runs and checks.

## How it works, simplest form

One unit has three parts:

1. One compute+inference node writes a small program for a task with a known answer.
2. One compute node runs that program and checks the output. The program never runs on your machine.
3. The promotion gate holds the result until a person says OK.

The **promotion gate** is the rule that decides whether a change may move forward. A correct result is held while human OK is missing. A wrong result is not allowed.

This unit is self-contained. It does not need the rest of the factory to run.

## Search: genomics, Liquid, protein folding, annealing

When a task has more than one way to solve it, the factory searches in small rounds (`boatfactory anneal`):

- **Genomics:** Split work into many small candidate pieces, read and compare their outputs, and keep only exact matches.
- **Liquid:** Adapt the model and check flow to the task — start with a fast, small pass and escalate only when a candidate needs deeper work.
- **Protein folding:** Judge a candidate only by whether it settles into a valid shape, meaning it passes the isolated compute check.
- **Annealing:** Try several candidates in an early round, keep the better survivors, and narrow the search over rounds until one verified winner reaches the promotion gate.

## From one unit to ensembles and grids

An **ensemble** is a small group of Boats working on one task. In this repo, one ensemble is 3 nodes: one compute+inference node writes, and two compute nodes check the same program.

A **grid** is several ensembles laid out in rows and columns. The live grid is 2 rows by 3 columns: 2 ensembles, 6 Boats. Each row is one ensemble.

```text
unit        1 compute+inference writes, 1 compute checks, the gate decides
ensemble    1 writer + 2 checkers = 3 Boats, one task
grid        2 ensembles = 2 rows by 3 columns = 6 Boats
factory     many grids, same rule in each one
```

## How it scales

Each ensemble is independent. It writes its own program, checks it on its own compute Boats, and sends its own result to the same gate. Adding grids does not change that rule.

If one grid is 6 Boats, then 10,000 grids is 60,000 Boats. That is a plan, not a live run. This repo did not create those Boats. The live grid created 6 Boats and stopped all 6.

A person still decides whether a result moves forward, at any size.
