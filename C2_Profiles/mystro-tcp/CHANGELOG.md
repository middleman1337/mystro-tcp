
## [v0.0.1] - 2026-12-09

### Changed

- Carried the profile in Go, the way the other transports of the estate carry themselves
- Added the peer service that dials an agent which waits for a peer and carries the messages between the agent and the team server
- Added the small interface on the loopback that the operator cli opens the link with
- Turned the peer service into a relay, because the agent asks for its tasking over the link the peer holds open
- Added the `callback_interval` parameter, the seconds between two questions for tasking
