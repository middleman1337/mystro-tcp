# TCP

This is the Mythic C2 Profile called tcp.  The upstream profile is written in
python and carries no server of its own.  This fork carries the profile in Go,
the way the other transports of the estate carry themselves, and adds the peer
service that the estate needs to reach an agent that waits for a peer.

## What the profile does

The agent of this profile does not call out.  It opens a tcp port on the host
and waits there.  Whoever dials that port becomes the peer of the agent, and
the messages of the agent travel over that socket.

The messages on the wire are the ones Mythic uses internally, `b64(uuid+data)`,
cut into frames:

| Bytes | Meaning |
|---|---|
| 4 | the size of the frame without the two counters |
| 4 | the number of the frames of the message |
| 4 | the number of this frame |
| the rest | the bytes of the frame |

The counters are big endian.  The agent reads the frames the same way, so the
peer of the agent has to write them the same way.

## The peer service of the estate

The service of this fork dials the agent on the address the operator names and
carries the messages between the agent and the team server.  The agent speaks
first, with its check in, and the service hands that message to the team
server the same way the other profiles of the estate do.  The service is a
relay: the agent of this profile has no way to ask for its tasking on its own,
so it asks over the link the peer holds open, and the service carries the
question to the team server and the answer back.

The service listens on the loopback of the estate on port 18085 and offers a
small interface:

```bash
curl -s http://127.0.0.1:18085/peers
curl -s -X POST http://127.0.0.1:18085/peers -d '{"host":"10.0.0.5","port":4444}'
curl -s -X DELETE http://127.0.0.1:18085/peers/10.0.0.5:4444
```

The operator cli of the estate does the same with `mystroctl connect`.

## The parameters of the profile

| Parameter | Meaning |
|---|---|
| `port` | the port the agent waits on |
| `localhost_only` | the agent waits on the loopback of the host only |
| `killdate` | the day the agent stops running |
| `callback_interval` | the seconds between two questions for tasking |
| `encrypted_exchange_check` | the agent does a key exchange with the team server |
| `AESPSK` | the crypto of the messages, `aes256_hmac` or `none` |

## How to install an agent in this format within Mythic

```bash
sudo ./mythic-cli install github https://github.com/middleman1337/mystro-tcp.git
```
