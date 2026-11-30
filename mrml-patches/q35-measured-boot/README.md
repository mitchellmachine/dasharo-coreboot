# Dasharo Q35 four-bank measured boot

This is an opt-in Q35 emulation configuration, not a firmware release. No default for physical platforms has changed.

The fragment uses coreboot's existing SHA-384 and SHA-512 producer options alongside SHA-1 and SHA-256. It was tested against Dasharo coreboot 5c6fccfa684266135fe785b864ba9be2dca0665e in a disposable Q35 VM with a compatible EDK II payload and software TPM. A cold boot after test-owner enrollment matched 32 of 32 live values on independent event-log replay (PCRs 0–7 across four banks).

The result is limited to the tested producer/payload pair. It does not constitute full MRML strict boot, physical hardware validation, or a claim that the older flattened snapshots contain support for the fragment. Do not provision these settings on a machine by copying a VM profile.
