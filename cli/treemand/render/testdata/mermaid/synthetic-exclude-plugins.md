```mermaid
flowchart LR
    %% partial tree: 1 command could not be read
    %% broken: exit 1
    n0["tool"]
    n1["build"]
    n2["image"]
    n3["cache"]
    n4["version"]
    n0 --> n1
    n1 --> n2
    n1 --> n3
    n0 --> n4
    classDef undiscovered stroke-dasharray: 4 3
    class n3 undiscovered
```
