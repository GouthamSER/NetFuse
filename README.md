<p align="center">
  <img src="docs/logo.svg" width="128" alt="NetFuse logo: three links fusing into one">
</p>

<h1 align="center">NetFuse</h1>

<p align="center"><sub>A bug-fixed edition of net-merge. The command is <code>netfuse</code>; <code>net-merge</code> still works on Linux and macOS.</sub></p>

<p align="center">
  <strong>Use all your internet connections at the same time.</strong><br>
  Combine Wi-Fi, Ethernet and phone hotspots, so downloads, games and browsers get the speed of every connection added up.
</p>

<p align="center">
  <sub>Original project by <a href="https://github.com/rohit267">Rohit Mahto (rohit267)</a> ·
  Bug-fixed and re-edited by <a href="https://github.com/GouthamSER">Goutham Josh</a></sub>
</p>

<p align="center">
  <a href="https://net-merge.org">Website</a> ·
  <a href="https://github.com/GouthamSER/NetFuse/releases/latest">Download</a> ·
  <a href="#android">Android</a> ·
  <a href="#install">Install</a> ·
  <a href="#whats-fixed-in-this-edit">What's fixed</a> ·
  <a href="#add-a-second-connection">Add a second connection</a> ·
  <a href="#troubleshooting">Troubleshooting</a> ·
  <a href="docs/DEVELOPING.md">How it works</a>
</p>

<p align="center">
  <a href="https://github.com/GouthamSER/NetFuse/actions/workflows/ci.yml"><img src="https://github.com/GouthamSER/NetFuse/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/GouthamSER/NetFuse/releases"><img src="https://img.shields.io/github/v/release/GouthamSER/NetFuse" alt="Latest release"></a>
  <a href="https://github.com/GouthamSER/NetFuse/releases"><img src="https://img.shields.io/github/downloads/GouthamSER/NetFuse/total" alt="Downloads"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/GouthamSER/NetFuse" alt="MIT license"></a>
  <img src="https://img.shields.io/badge/platforms-Windows%20%7C%20macOS%20%7C%20Linux%20%7C%20Android-blue" alt="Windows, macOS, Linux and Android">
  <a href="https://buymeacoffee.com/rohit267"><img src="https://img.shields.io/badge/Buy%20me%20a%20coffee-rohit267-FFDD00?logo=buymeacoffee&logoColor=black" alt="Buy me a coffee"></a>
  <a href="https://paypal.me/champdev"><img src="https://img.shields.io/badge/Donate-PayPal-00457C?logo=paypal&logoColor=white" alt="Donate with PayPal"></a>
</p>

<p align="center">
  <a href="https://trendshift.io/repositories/301802?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-301802" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/301802/daily?language=Go" alt="rohit267%2Fnet-merge | Trendshift" width="250" height="55"/></a>
  <a href="https://trendshift.io/repositories/301802?utm_source=trendshift-badge&amp;utm_medium=badge&amp;utm_campaign=badge-trendshift-301802" target="_blank" rel="noopener noreferrer"><img src="https://trendshift.io/api/badge/trendshift/repositories/301802/weekly?language=Go" alt="rohit267%2Fnet-merge | Trendshift" width="250" height="55"/></a>
</p>

<p align="center">
  <img src="docs/demo.gif" width="600" alt="Speed test on a Mac with Wi-Fi and an Android phone: the netfuse menu shows both connections carrying traffic, and the download reaches about 326 Mbit/s">
  <br>
  <sub>A Mac with Wi-Fi + an Android phone. The menu shows both connections working at once. <a href="docs/demo.mp4">Watch the full 45-second video.</a></sub>
</p>

netfuse uses all your network adapters together. It works on **Windows, macOS and Linux**. It is free.
There is no account, no server and no VPN.

A real test with Wi-Fi + an Android USB tether + an iPhone hotspot, 9 downloads at once:
**232-303 Mbit/s**. The fastest connection alone gave about 121 Mbit/s.

| Windows: hover the icon | Windows: the menu | macOS: the menu bar |
|---|---|---|
| ![Tooltip: Merging, speed of each adapter and the total](docs/tray-tooltip.png) | ![Menu: total, each adapter's speed and flows, IPv6 option, Pause merging, Quit](docs/tray-menu.png) | ![macOS menu: total 399 Mbit/s, en0 and feth0 each with their flows, Pause merging, Quit](docs/tray-menu-macos.png) |

## What's fixed in this edit

NetFuse is a bug-fixed edition of **net-merge**, edited by **Goutham Josh**. The idea, the design and
nearly all of the code are by **Rohit Mahto (rohit267)**, the original developer, and stay his. This edit
fixes bugs found in a code review, adds a tray icon and logo, and adds tests for each fix.

| Bug | Fix |
|---|---|
| An adapter that is unplugged and plugged back in (a USB tether, say) while a connection was still open kept its old interface index, so new connections failed and its speed read zero. | The index is refreshed on every re-scan. |
| The SOCKS5 proxy exited on a temporary accept error such as "too many open files". A slow dial could also lose its failure reply to the 15 s handshake deadline. | It waits briefly and keeps serving; the deadline is cleared once the handshake is done. |
| A SOCKS5 connection that was half-closed, with a peer that never finished, stayed open forever. | It closes after 60 s with no data. |
| A dead host cost 8 s per adapter before giving up. | One 8 s budget in total, half per adapter, so there is still one failover. |
| `netfuse limit` requests (a folder every user can write to) were not range-checked, and unknown adapter names could grow `limits.json` without end. | Speed must be 0 to 1,000,000 Mbit/s, names are limited to 256 bytes, and at most 64 caps are kept for unknown adapters. |
| On Linux another user could bind the `@netfuse` lock socket first and fool `netfuse off` and `netfuse limit`. | The other end of the socket must belong to root or to you. |
| `-ipv6 off` was silently replaced by *auto* when the IPv6 box was clicked in the tray. | The box is greyed out in that mode. |

Details are in [CHANGELOG.md](CHANGELOG.md). New tests are in `internal/engine/regress_test.go`,
`internal/state/limitrequest_test.go` and `internal/icon/icon_test.go`.

**Names:** the program, the command and the files are now `netfuse` (the original was `net-merge`). On Linux
and macOS the installer also adds a `net-merge` command that runs `netfuse`. Your saved speed limits are
found again, because NetFuse reads the old `net-merge` settings folder when it has no folder of its own.

**Install source:** the installers below download releases of this repository. To build it yourself you need
Go 1.27 or newer:

```
git clone https://github.com/GouthamSER/NetFuse.git && cd NetFuse
go test ./...
go build -ldflags "-X main.version=0.4.0" -o netfuse ./cmd/netfuse
```

On Linux give it its network rights once with
`sudo setcap cap_net_admin,cap_net_raw+ep ./netfuse`, then run `./netfuse tray`. Windows and macOS build
steps are in [docs/DEVELOPING.md](docs/DEVELOPING.md#build).

## How it helps

netfuse gives every new connection to one of your links. When an app opens many connections, they
spread over all your links.

- **Good for:** Steam and game downloads, browsers, system updates, cloud uploads (Google Drive),
  download managers like IDM, torrents.
- **Not for:** one single connection. One connection always uses one link, so one big file from one
  connection does not get faster. Browsers can split a download into several connections; see the tip
  under [Use it](#use-it).
- **Works for every app**, TCP and UDP, IPv4 and IPv6. You do not set up a proxy.
- **Smart:** faster links get more connections. A link with no internet gets none until it works again.
- **Safe:** if netfuse crashes, your internet keeps working.
- **Light:** about 0.18 CPU cores per 100 Mbit/s.

## Install

**macOS and Linux**: paste this into a terminal.

```
curl -fsSL https://raw.githubusercontent.com/GouthamSER/NetFuse/main/install.sh | sh
```

**Windows**: paste this into PowerShell.

```
irm https://raw.githubusercontent.com/GouthamSER/NetFuse/main/install.ps1 | iex
```

Antivirus blocked it? Download [netfuse-setup.exe](https://github.com/GouthamSER/NetFuse/releases/latest/download/netfuse-setup.exe)
and double-click it instead.

That's it: netfuse is installed and its icon appears in the menu bar or tray. On Linux the script
uses your package manager (apt, dnf, zypper, apk or pacman) and on macOS Homebrew when you have it, so
netfuse updates with the rest of your system. To start it at sign-in, tick *Start at sign-in* in its menu.

**Android**: see [Android](#android) below.

> **Want to choose the connection for each app?** [RoutEngine](https://routengine.net/?utm_source=netfuse&utm_medium=readme-callout) is the
> upgraded commercial version of netfuse, for Windows, macOS and Linux. Pick an adapter per app, add a fallback, and set a speed
> limit or data cap per app. Free for personal use, Pro for work.

<details>
<summary><strong>Rather type the commands yourself?</strong> One block per system, each ready to paste.</summary>
<br>

**macOS without Homebrew**:

```
curl -fsSL https://github.com/GouthamSER/NetFuse/releases/latest/download/netfuse-macos-universal.tar.gz | tar -xz -C /tmp netfuse && sudo /tmp/netfuse install && netfuse tray
```

**Any other Linux** (any CPU):

```
curl -fsSL https://github.com/GouthamSER/NetFuse/releases/latest/download/netfuse-linux-$(uname -m).tar.gz | tar -xz -C /tmp netfuse && sudo install -m 755 /tmp/netfuse /usr/local/bin/ && sudo setcap cap_net_admin,cap_net_raw+ep /usr/local/bin/netfuse
```

**Windows by hand**: download [netfuse-setup.exe](https://github.com/GouthamSER/NetFuse/releases/latest/download/netfuse-setup.exe)
and run it. Windows may warn because the app is not signed yet: click *More info*, then *Run anyway*.
There is also a [portable zip](https://github.com/GouthamSER/NetFuse/releases/latest/download/netfuse-portable.zip).

Then start it with `netfuse tray` (Linux, macOS) or from the Start menu (Windows).
</details>

<details>
<summary><strong>Good to know</strong></summary>
<br>

- **Which CPUs:** x86-64, ARM64 and Apple Silicon, ARMv7, ARMv6 (Raspberry Pi), x86 32-bit, RISC-V,
  PowerPC (ppc64le), s390x and LoongArch.
- **No password prompts:** the Linux packages give netfuse the network rights it needs (`setcap`), and on
  macOS `netfuse install` adds one rule so that only `netfuse tray` can run as root without a password.
- **Linux tray icon:** needs a desktop with StatusNotifierItem support: KDE, XFCE, Cinnamon, LXQt, Budgie,
  or GNOME with the *AppIndicator and KStatusNotifierItem Support* extension (Ubuntu already has it).
- **Firewall:** if it blocks unknown traffic, trust the `netfuse` interface
  (for example `firewall-cmd --zone=trusted --add-interface=netfuse`).
- **Signed repositories:** apt, dnf, zypper and pacman use the key in
  [`packaging/apt-signing-key.asc`](packaging/apt-signing-key.asc), fingerprint
  `0168 C7AB 7772 1656 9048 11AE 904F 61E7 F4F1 C2A1`.
</details>

## Android

netfuse for Android uses Wi-Fi and mobile data at the same time. No root, no account, no server. It is
new (beta).

1. On your phone, download
   [net-merge-android.apk](https://github.com/net-merge/android/releases/latest/download/net-merge-android.apk).
2. Open it and install it. If Android asks, allow your browser or file manager to install apps.
3. Open **netfuse**, tap the power button and tap **OK** on the VPN prompt.
4. Optional: add the **netfuse** tile to Quick Settings to turn it on and off with one tap.

It needs Android 8.0 or newer.

- **Faster:** apps that open many connections at once, like web pages, torrents, cloud backups and download
  managers (ADM with several parts).

**Limitations**

- **One connection stays on one network.** A Play Store download, a single browser download and one video
  mostly use one connection, so they don't get faster. We measured a 1 GB Play Store download: all of it went
  over one connection. Splitting one connection over two networks needs a server in the middle, and netfuse
  doesn't use one.
- **Mobile data stays on** while netfuse runs, so keep an eye on your data plan.
- **One VPN at a time:** Android lets only one VPN app run, so netfuse can't run next to another VPN.
- **Problems?** [Open an issue](https://github.com/GouthamSER/NetFuse/issues/new/choose) and pick *Android*.
  The code is in [net-merge/android](https://github.com/net-merge/android).

## Uninstall

**macOS and Linux**: paste this into a terminal. It stops netfuse and removes it the way it was
installed (Homebrew, apt, dnf, zypper, apk, pacman or the download), with its repository and key.

```
curl -fsSL https://raw.githubusercontent.com/GouthamSER/NetFuse/main/install.sh | sh -s -- uninstall
```

**Windows**: paste this into PowerShell, or use *Settings > Apps > Installed apps > netfuse > Uninstall*.

```
& "$env:ProgramFiles\NetFuse\netfuse.exe" quit; Start-Process "$env:ProgramFiles\NetFuse\unins000.exe" '/SILENT' -Verb RunAs -Wait
```

Your network goes back to normal as soon as netfuse stops: it removes its virtual adapter and routes
when it quits, and even after a crash.

<details>
<summary><strong>Rather type the commands yourself?</strong> One block per way you installed it.</summary>
<br>

Each block first stops the tray and turns off start at sign-in, then removes netfuse.

**macOS without Homebrew**:

```
netfuse quit; netfuse autostart off; sudo netfuse uninstall
```

**Any other Linux** (the download):

```
netfuse quit; netfuse autostart off; sudo rm -f /usr/local/bin/netfuse
```

**Windows portable zip**: run `netfuse.exe autostart off` in its folder, quit the tray, then delete the folder.

**NixOS**: remove `programs.netfuse` (and the `netfuse` input) from your configuration and rebuild.
</details>

### NixOS

```nix
# flake.nix
inputs.netfuse.url = "github:GouthamSER/NetFuse";

# configuration.nix (with `inputs` passed via specialArgs)
imports = [ inputs.netfuse.nixosModules.default ];
programs.netfuse = {
  enable = true;
  autostart = true;   # optional: start the tray in every graphical session
};
```

To try it without installing: `sudo nix run github:GouthamSER/NetFuse -- run`.

## Add a second connection

netfuse needs **two or more** real connections. Use Wi-Fi plus one of these: a phone (USB tethering or
hotspot), an Ethernet cable, or a second Wi-Fi. Plug it in and netfuse adds it within a few seconds.
When you unplug it, its connections move to the others.

**Windows and Linux:** plug the phone in and turn on *USB tethering* (Android) or *Personal Hotspot*
(iPhone). That is all.

**Mac with an iPhone** (nothing extra to install)
1. Plug the iPhone in with a cable. Tap *Trust* on the iPhone if it asks.
2. On the iPhone, open *Settings > Personal Hotspot* and turn on *Allow Others to Join*.
3. An **iPhone USB** network appears on the Mac. netfuse adds it in a few seconds.

**Mac with an Android phone** (needs the app **TetherKit**)

macOS cannot use Android USB tethering by itself. The app **TetherKit** adds that support.
1. Install and open TetherKit.
2. Plug the phone in and turn on *USB tethering* in the phone's settings.
3. Click **Apply** in TetherKit. netfuse adds the new network in a few seconds.

> **Start netfuse first, then connect the Android phone.** macOS drops the TetherKit connection each
> time netfuse starts or quits. Pausing and resuming is safe: netfuse keeps its virtual adapter while
> paused. If the phone link disappears, click **Apply** in TetherKit again. The iPhone is not affected.

A phone uses its mobile data, so part of your traffic goes through it while netfuse runs. Quit
netfuse when you do not want that.

## Use it

1. Start netfuse. A tray icon appears (menu bar on Mac).
2. The icon is **green** when it is merging and **grey** when it is paused.
3. **It pauses by itself** when fewer than two connections have internet, because there is nothing to
   merge, and the menu says *Paused: one connection*. It **starts again by itself** when a second
   connection works. If you pause or start it yourself, that choice wins: it will not start again after
   you paused it. Untick *Pause when there is only one connection* in the menu to switch this off, or run
   `netfuse tray -auto-pause=false`.
4. **Hover** the icon to see the speed of each connection and the total.
5. **Right-click** the icon (on Mac, click it) to open the menu. It shows each connection's speed, how
   many connections netfuse gave it, and the buttons *Pause merging* / *Start merging* and *Quit*. The
   line above *Quit* is the version you are running, like `v0.3.3`. It reads the newest release number
   from GitHub (at start, and again every 6 hours) and turns into *Update to v0.3.4* if there is one;
   click it to open the release page. Click a connection to cap it at 1, 2, 5, 10, 20, 50 or 100 Mbit/s
   (or *Unlimited*). For any other speed, from a terminal: `netfuse limit "Ethernet 2" 25` (Mbit/s; 0 or
   `unlimited` removes the cap), and `netfuse limit` lists what is set. The cap covers its downloads and
   uploads and is remembered after a restart. Only traffic netfuse relays is capped: an app bound directly
   to an adapter (for example qBittorrent on a fixed interface) ignores it.
6. To start it at sign-in: tick *Start at sign-in* in the menu (or the box in the Windows installer, or run
   `netfuse autostart on`). On a Mac this needs `sudo netfuse install` once.

Tips:
- Torrent clients already use every connection. Leave qBittorrent's network interface on *Any interface*.
- **Faster browser downloads.** A browser downloads a file over one connection, so it uses one link. Chrome,
  Edge, Brave and other Chromium browsers can split it over several connections instead:
  1. Open `chrome://flags/#enable-parallel-downloading` (Edge: `edge://flags/#enable-parallel-downloading`,
     Brave: `brave://flags/#enable-parallel-downloading`).
  2. Set *Parallel downloading* to *Enabled* and click *Relaunch*.

  Firefox has no such setting; for big files use a download manager, for example `aria2c -x 8 -s 8 <link>`.
  Splitting only helps when the server allows downloading parts of a file, which most large download
  sites do.
- Leave *Use all adapters (IPv6 only if every adapter has it)* ticked. Untick it only if you must reach a
  site that only has IPv6. If you started with `-ipv6 off`, the box is greyed out and IPv6 stays off.
- `netfuse list` shows which connections are used and why others are skipped. `netfuse status`
  shows live numbers.

## Troubleshooting

<details>
<summary><strong>A second connection does not make things faster</strong></summary>
<br>

You only gain speed when each connection reaches the internet by its own path. Wi-Fi from your home
router plus a phone on mobile data works. Wi-Fi and Ethernet plugged into the **same router** do not: they
share one internet line, so the total stays the same.

Also remember that one connection always uses one link. Many parallel connections (Steam, browsers,
download managers) are what speed up. Run `netfuse status` to see how many connections each link carries.
</details>

<details>
<summary><strong>It does nothing while a VPN is on</strong></summary>
<br>

A VPN app on your computer (ProtonVPN, NordVPN and others) sends all your internet through itself.
netfuse then has nothing to share, so nothing gets faster. Using the VPN on only one link is not
safe either: anything sent over the other link skips the VPN.

Fix: set up the VPN on your routers instead, and turn the VPN app off on the computer. Most VPN
providers have a guide for routers. netfuse then works as normal, and all your traffic still goes
through the VPN.
</details>

<details>
<summary><strong>A connection does not show up</strong></summary>
<br>

Run `netfuse list`. It shows which connections are used and why the others are skipped, for example
"no default gateway" (the link has no internet yet).

- **iPhone on a Mac:** plug it in, tap *Trust*, and turn on *Settings > Personal Hotspot > Allow Others to
  Join*. If the **iPhone USB** network in *System Settings > Network* stays inactive, turn off its
  **Disable unless needed** switch.
- **Android on a Mac:** install **TetherKit** and click **Apply** (see above).
- **Phone on Windows:** if the phone does not appear in *Network Settings*, install your phone maker's USB
  driver.
</details>

<details>
<summary><strong>The Android connection disappears on a Mac</strong></summary>
<br>

macOS drops the TetherKit connection each time netfuse starts or quits (pausing and resuming is safe).
Start netfuse first, then connect the phone. If it vanishes, click **Apply** in TetherKit again.
</details>

<details>
<summary><strong>Windows uses only one network</strong></summary>
<br>

Windows can switch Wi-Fi off when Ethernet is plugged in. Open the Group Policy Editor (`gpedit.msc`),
go to *Computer Configuration > Administrative Templates > Network > Windows Connection Manager*, and set
**Minimize the number of simultaneous connections to the Internet or a Windows domain** to **Disabled**.
</details>

<details>
<summary><strong>macOS says it cannot open netfuse, or Windows says "protected your PC"</strong></summary>
<br>

The apps are not code-signed yet. On macOS run `xattr -d com.apple.quarantine netfuse`. On Windows click
*More info*, then *Run anyway*.
</details>

<details>
<summary><strong>The menu says "Paused: one connection"</strong></summary>
<br>

netfuse only has something to do with two or more connections that have internet, so it waits. Plug
in or connect the second one (see *Add a second connection*) and it starts by itself after a few seconds.
To merge anyway, choose *Start merging* (it then stays on until a second connection has come and gone), or
untick *Pause when there is only one connection*.

Switching merging on or off cuts the connections that are open at that moment, which is why it waits 10
seconds with nothing moving before pausing (2 minutes if a download or upload is still going) and
3 seconds before resuming,
and never switches by itself more than once every 30 seconds.
</details>

<details>
<summary><strong>I cannot find the tray icon</strong></summary>
<br>

On Windows it may be behind the `^` arrow next to the clock. On macOS it is in the menu bar. On Linux the
desktop needs StatusNotifierItem support (KDE, XFCE, Cinnamon, LXQt, Budgie, or GNOME with the *AppIndicator
and KStatusNotifierItem Support* extension).
</details>

<details>
<summary><strong>A site asks me to log in again</strong></summary>
<br>

netfuse may use a different IP for each connection, and some sites tie your login to one IP. That is a
limit of splitting connections over several links.
</details>

## Commands

```
netfuse tray            tray icon (the normal way to run it)
netfuse on | off        start / pause merging in the running tray
netfuse quit            pause and close the tray
netfuse status | list   live numbers / which connections are used
netfuse autostart on|off|status
netfuse socks           plain SOCKS5 proxy on 127.0.0.1:1080 (no admin, per app)
netfuse cleanup         remove leftover routes after a crash
netfuse install         macOS only: `sudo netfuse install` (see above)
```

More flags and details are in [docs/DEVELOPING.md](docs/DEVELOPING.md).

## Want to choose the connection for each app?

[RoutEngine](https://routengine.net/?utm_source=netfuse&utm_medium=readme) is the upgraded version of netfuse, by the same developer. Run Steam over both connections, your browser over Ethernet with Wi-Fi as a backup, and another app over Wi-Fi alone. Set a speed limit or a data cap per app. For Windows, macOS and Linux. Free for personal use, Pro for work.

<a href="https://routengine.net/?utm_source=netfuse&utm_medium=readme-screenshot">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/routengine-overview.png">
    <img src="docs/routengine-overview-light.png" width="100%" alt="RoutEngine with WiFi and Ethernet online and three apps, each routed its own way: Steam over both, Brave over Ethernet with a WiFi backup and a data cap, curl over WiFi">
  </picture>
</a>

**[Get RoutEngine](https://routengine.net/?utm_source=netfuse&utm_medium=readme)**

Building a college project? [DormHost](https://dormhost.dev/?utm_source=netfuse&utm_medium=readme), also by the same developer, puts it online: Node.js, Python or Docker with a database, 30 days free.

## Good to know

- Needs admin (Windows), `CAP_NET_ADMIN` (Linux) or `sudo netfuse install` once (macOS).
- Some sites tie your login to one IP. netfuse may use a different IP for each connection, so such a
  site can ask you to log in again.
- If your connections differ in IPv6 support, sites that only have IPv6 are not reachable while the box
  above is ticked.

## More

- What changed in each version: [CHANGELOG.md](CHANGELOG.md)
- New versions come out once a week when something changed. Important fixes come out right away.
- How it works, building from source, tests: [docs/DEVELOPING.md](docs/DEVELOPING.md)
- Want to help? [CONTRIBUTING.md](CONTRIBUTING.md). Found a security problem? [SECURITY.md](SECURITY.md)
- License: MIT, see `LICENSE`. Third-party parts: `THIRD-PARTY-NOTICES.md`.

## Credits

- **Original developer:** [Rohit Mahto (rohit267)](https://github.com/rohit267), author of net-merge, MIT
  licensed. His copyright notice in `LICENSE` is unchanged.
- **Bug fixes and README edit:** [Goutham Josh](https://github.com/GouthamSER).

## Support

netfuse is free. If it saves you time, you can support the original developer: [buy him a coffee](https://buymeacoffee.com/rohit267) or [donate with PayPal](https://paypal.me/champdev). Thank you!

## Doctor and backup-only adapters

```
netfuse doctor                  # test each adapter: internet, DNS, what is wrong
netfuse run -backup "Ethernet 3"  # use this adapter only when the others are down
```

In the tray, open an adapter's submenu and tick *Backup only*. The choice is saved. A small internet
check still runs on a backup adapter, so it uses a little data.
