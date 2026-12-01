# Alexandria notebooks

Each notebook starts a local lab and sends requests to the Alexandria binaries. You can read the saved outputs on GitHub or run the cells yourself. The Spanish manual [*Alexandria en la práctica*](manual/alexandria-en-la-practica.pdf) follows a separate energy example with [its own profiles, rules and messages](manual/examples/).

From the repository root, start JupyterLab with:

```sh
make tutorial
```

The launcher builds the binaries, creates a Python environment under `tutorial/.venv` on first use and opens the first notebook. The lab uses free local ports and a file-backed clock so you can observe the effect of a change in release dates immediately.

| Exercise | What to look for |
| --- | --- |
| [Compile a profile](01_dsl_and_alexandriac_compiler.ipynb) | Compare the files generated from a YAML profile and see which changes require a new major version. |
| [Publish a release](02_alexandria_server_governance_and_pub.ipynb) | Follow a draft through approval, then retrieve the signed listing and published files. |
| [Check a DSP request](03_alexandria_client_sync_and_dsp_proxy.ipynb) | Send an offer through the proxy and inspect the decision and the event it records. |
| [Change and revoke a version](04_f6_lifecycle_transitions_agreements_and_revocation.ipynb) | Advance the clock across the grace period. Compare the outcome for a new offer and an existing agreement. |
| [Investigate failures](05_resilience_security_and_negative_cases.ipynb) | Try a rejected request, inspect its error code and observe what happens when the Hub stays offline. |

## Run the exercises from a terminal

```sh
make tutorial-exec
```

This executes all five notebooks and writes their new outputs into the notebook files. For a single exercise, run `python3 tutorial/run.py exec -f 04 -v`. The local processes, clock and HTTP helpers used by the notebooks are defined in [lab.py](lab.py).
