# zf

A tiny zero-filler for newer Macs. It writes zeros to a disk device, because apparently I looked at a perfectly good drive and thought, “I should learn about device files by overwriting this.”

It works. It is also **slow as sh!t**. Consider that part of the educational experience.

> [!CAUTION]
> **This program is destructive.** It overwrites the selected disk with zeros and can permanently destroy data. Choose the wrong disk and the lesson may be considerably more expensive than expected. Use it only on a device you own or are explicitly authorised to erase, and back up anything you care about first. You are responsible for verifying the target. The confirmation prompt is not a safety net; it is a final opportunity to reconsider your life choices.

## What It Does

`zf` opens macOS's raw device path (`/dev/r<disk-id>`), reads the device's block size and count using disk `ioctl`, prints some pretty device details, and asks you to type `y`. If confirmed, it writes zero-filled chunks until it has covered the reported blocks, then flushes the writes.

The goal was to learn how device files work and poke at some low-level macOS APIs. The goal was **not** to win a disk-erasing speed contest.

## Requirements

- macOS with the disk-device `ioctl` calls used by this program
- Go 1.27.4 or newer, as specified in `go.mod`
- Permission to write to the target device (which may require elevated privileges)

This is a learning project, not a polished cross-platform disk utility. Other operating systems and device types are untested.

## Build

```sh
go build -o zf .
```

## Usage

Pass one or more macOS disk identifiers **without** the `/dev/r` prefix:

```sh
# If you built the executable...
sudo ./zf <disk-id> [<disk-id> ...]

# Or, if you want to be brave
sudo go run . <disk-id> # after cloning the repository, of course.
```

For example, `diskN` is shown here as a placeholder, and is not a recommendation or a real target. Find and verify the correct identifier using macOS tools such as `diskutil list` before doing anything. Do not copy a command from a README and hope for the best.

The program prints information about each target and requires the exact lowercase response `y` to continue. Anything else cancels that target. It reports progress while writing; progress is not a performance feature.

## Demo

The exciting part is when it starts writing zeros. Spoiler: that’s also the whole demo.

![Demo of zf zero-filling a disposable test device](demo.gif)

Recorded using a disposable test device. **NEVER use this as a reason to run the program on a disk containing data you need**.

## Important Limitations

- Zero-filling is not a guarantee of secure data erasure. Modern storage devices, including SSDs, may use wear-levelling, remap blocks, or behave in other ways that make a host-level overwrite an unreliable sanitisation method.
- The program trusts the block geometry and disk identifier you give it. It does not check whether you meant a whole disk or a partition. Verify the target yourself.
- It does not unmount the device, check whether it is in use, or request exclusive access. Avoid running it on mounted or active disks.
- It does not read the disk back to verify the result. If a write fails or the process is interrupted, the disk may be only partially zero-filled; there is no resume or rollback. If one target fails, later targets in the same command are not attempted.
- There is no recovery button. Back up first, verify twice, and assume the data is gone once you confirm.

## Disclaimer

This software is provided “as is”, without warranty. Use it entirely at your own risk. I made it to learn; your data did not volunteer to be part of the curriculum.
