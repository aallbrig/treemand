```mermaid
flowchart LR
    %% partial tree: 1 command could not be read
    %% broken: exit 1
    n0["tool"]
    n1["build"]
    n2["image"]
    n3("plugins")
    n4["deep"]
    n5["deeper-image"]
    n0 --> n1
    n1 --> n2
    n0 --> n3
    n3 --> n4
    n4 --> n5
```
