```mermaid
flowchart LR
    %% partial tree: 1 command could not be read
    %% broken: exit 1
    n0["tool"]
    n1["build"]
    n2["image"]
    n3["cache"]
    n4("plugins")
    n5["broken"]
    n6["deep"]
    n7["deeper-image"]
    n8["version"]
    n0 --> n1
    n1 --> n2
    n1 --> n3
    n0 --> n4
    n4 --> n5
    n4 --> n6
    n6 --> n7
    n0 --> n8
    classDef undiscovered stroke-dasharray: 4 3
    class n3 undiscovered
    classDef failed stroke-dasharray: 1 3,stroke-width: 2px
    class n5 failed
```
