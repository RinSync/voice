# Build SFU

Status: draft / 0.1.0

Go/Pion WebRTC; community authority issues short-lived room-scoped grants. SFU checks membership before signaling, isolates rooms, expires grants and supports TURN. Initial room authorization precedes SDP and media forwarding.

## Acceptance criteria

- Component follows the versioned protocol and fails closed on unsupported versions.
- Unit and integration tests cover invalid inputs and authorization failures.
- Cross-instance behavior is verified with independent authorities before claiming compatibility.
- No secrets in Git; document known limitations and deployment requirements.
