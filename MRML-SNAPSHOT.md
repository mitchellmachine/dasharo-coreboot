# Dasharo source snapshot: msi_ms7d25_v1.1.8

- Upstream: https://github.com/Dasharo/coreboot.git
- Upstream commit: 47e2b5603c2d30b96b64dc5d9fdacf3a0fb03f27
- Build config: configs/config.msi_ms7d25_ddr5

The main branch tracks MSI PRO Z690-A DDR5; q35 tracks the independently
released QEMU Q35 image. Each is a separate root snapshot with no imported
history. MRML-UPSTREAM-PINS.psv records URLs, full commits, tree IDs and
component dispositions. Tree import preserves Git file modes and symlinks.
The upstream .gitmodules files are reference metadata only; this tree has
no Gitlinks. Each component retains its original license and notices.

This is not an official Dasharo release, an offline build distribution,
or a ready-to-flash firmware image. The unchanged upstream build recipes
expect nested Git repository metadata and may fetch upstream. Use a separate
upstream build checkout at the pinned tag and verify the dependency commits
from the manifest when testing changes to this snapshot. Do not substitute
one platform's firmware for the other. No build from the flattened tree has
been verified.

- MSI guide: https://docs.dasharo.com/unified/msi/building-manual/
- Q35 guide: https://docs.dasharo.com/variants/qemu_q35/building-manual/

The dasharo-blobs assets used in both builds, and the MSI Intel FSP,
flash descriptor and Management Engine inputs, remain external: obtain
them from their pinned upstream sources under the applicable terms.
The two included Intel microcode files on main are unchanged and their
redistribution notice is in 3rdparty/intel-microcode/license.
No owner keys, locally generated firmware or hardware dumps are included.

To update, resolve a new official release tag in a separate shallow clone.
Compare its build config and dependency Gitlinks against the lock, check
payload build defaults, and verify the full commit and tree of each change.
Keep platform variants separate, preserve notices and review changed asset
rights before publishing. Test the new build in an isolated fixture.
