# AnyDesk-Desktop

Low-latency remote workstation companion (`v9.7.15`) built around the **DeskRT** video codec—coordinating unattended address-ID routing, inbound session queues, invitation links, and encrypted clipboard/file exchange across enterprise networks.

<p align="center">
<img width="3157" height="1617" alt="images1" src="https://github.com/user-attachments/assets/45375e90-b4c8-42e2-803e-d9044c3d3792" />
<img width="2360" height="2068" alt="images2" src="https://github.com/user-attachments/assets/9db6774f-add4-4019-b044-cfe91d63737d" />


## DeskRT Low-Latency Session Pipeline
- **Adaptive bitrate profiles**: tunes frame pacing and color subsampling under constrained links via [`DeskRtCodec.cs`](files/DeskRtCodec.cs).
- **Managed session queues**: orders inbound support requests and expiring invitation tokens cleanly in [`SessionQueue.cs`](files/SessionQueue.cs).

<p align="center">
<img width="2634" height="2068" alt="images3" src="https://github.com/user-attachments/assets/4936dbc5-c0af-4cb3-8bfb-b66b7534d1ff" />
<img width="2222" height="1782" alt="images4" src="https://github.com/user-attachments/assets/db7ef59e-b253-4819-ab6f-69fd03bd762b" />


## Address ID Routing and Build Target
1. Normalize numeric peer IDs and alias namespaces offline using [`RelayAddress.cs`](files/RelayAddress.cs).
2. Inspect `.NET 8` project properties in [`DeskRtSession.csproj`](files/DeskRtSession.csproj).
<img width="2634" height="2068" alt="images5" src="https://github.com/user-attachments/assets/58ed3baf-e06c-4603-8321-ce4a2ed13e69" />
