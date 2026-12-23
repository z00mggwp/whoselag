> **Note:** This project is no longer actively developed. The code and releases stay available.

# whoselag

The game stutters, the call breaks up. Is it your Wi-Fi, your provider, or the server? `whoselag` measures all three at the same time and tells you.

```
  your router    ▁▁▁▁▁▁▁x▁x▁▁▁xx▁▁▁▁▁▁x▁▁▁▁▁▁▁x▁▁▁▁▁▁xx▁▁  usual    4 ms  worst    7 ms  lost  20%  spikes 0
  your provider  ▂▁▁▂▁▁▁▁▁▁▁x▁▁▂▁▁▂▁▁▁x▁xx▂▁▁▁x▁▁▁▂▁▁▁▁▂x  usual   14 ms  worst   18 ms  lost  15%  spikes 0
  10.70.0.2      ▂▂▂▂x▂▂▂xx▂▂▂▂x▂▂▂▂▂▂x▂xx▂▂▂▂▂▂▂▂▂▂x▂▂▂▂  usual   24 ms  worst   29 ms  lost  20%  spikes 0

> The trouble is at home, between this computer and the router. Your provider cannot help.
  Try another network cable and another socket of the router.
  Look whether another device at home is uploading or downloading a lot, then restart the router.
```

This is from the test network described below, with 15% loss between the computer and the router. The higher the bar, the slower the answer; `x` is a lost one.

One small file for Windows, Linux and macOS. No installation, no administrator.

With [Scoop](https://scoop.sh):

```
scoop bucket add z00 https://github.com/z00mggwp/scoop-bucket
scoop install z00/whoselag
```

## Use

Download the file for your system from [Releases](https://github.com/z00mggwp/whoselag/releases), run it in a terminal, and play or call as usual while it measures.

| | |
|---|---|
| `whoselag` | one minute |
| `whoselag --seconds 600` | ten minutes, for trouble that comes and goes |
| `whoselag --target play.example.com` | the way to one server, for example of your game |
| `whoselag --json` | for scripts |
| `whoselag --lang tr` | Turkish |

On Linux and macOS, run `chmod +x` on the file first. macOS also blocks programs without a paid signature: allow it in System Settings > Privacy & Security.

## How it knows

Twice a second it pings your router, the first station of your provider, and the internet. A ping to the internet has to pass the other two. So

- trouble in all three places begins at home,
- trouble in the last two begins on your line,
- trouble only in the last one begins further away.

A router that answers slowly while the internet is fine is not blamed. Many routers treat pings as unimportant.

The [test](test/network.sh) builds a small internet with a home, a provider and a server, breaks one link after the other, and checks that the right one is blamed.

## What it cannot tell

- Whether the line is broken or only full. If someone at home uploads a video, that looks like trouble on the line. The answer reminds you of it.
- Some routers and providers do not answer pings. Then it says which parts it cannot tell apart.
- With a VPN it measures the VPN. It warns you when it sees one.
- Only IPv4 for now.

It sends pings to 1.1.1.1 (Cloudflare) and 8.8.8.8 (Google), or to the server you name, and nothing else. The result contains no addresses, so you can show it to others.

## Build

```
go build
```

MIT
