# Container and VM network security

This document records the security model for container and VM networks. It is
a reference, not an automatic firewall configuration. Inspect the host before
writing rules, and keep live network details out of the public repository.

## Current container boundary

NightForge container profiles run through rootless Podman:

- the runtime uses bridge networking;
- the image process runs as the non-root `operator` user;
- only the caller-selected `WORK_DIR` is mounted at `/work:z`;
- the runtime adds `NET_RAW` and `NET_ADMIN` because several security tools
  need raw socket or interface control behavior;
- no container profile is started automatically by the repository.

The actual bridge subnet is host/tooling state. Inspect it locally instead of
copying a network value into public documentation:

```bash
podman network inspect podman
```

## VM networks

VM networking belongs to the host virtualization stack, not to NightForge's
container profiles. Inspect the active libvirt network locally before writing
firewall rules:

```bash
virsh net-list --all
virsh net-dumpxml <network-name>
```

Do not publish the resulting host-specific subnet or interface details in this
repository.

## Firewall rule shape

If the operator chooses to document or automate rules locally, derive the
subnets from the host rather than copying a public example. Express the intent
first, then translate it into the host's actual firewall frontend:

```text
PODMAN_SUBNET = subnet reported by podman network inspect
VM_SUBNET       = subnet reported by virsh net-dumpxml

allow outbound traffic from PODMAN_SUBNET
allow traffic within PODMAN_SUBNET
allow VM_SUBNET traffic only when the VM network requires it
allow outbound traffic from VM_SUBNET
```

Review effective rule ordering, NAT behavior, interface names, and the exact
firewall syntax before applying anything. Do not paste these intent statements
into a shell as commands.

## Security principles

- Containers may need outbound network access for package installation and
  approved reconnaissance workflows.
- Containers should not receive broad host filesystem access.
- External networks should not initiate connections to container or VM services
  unless the operator explicitly exposes a per-engagement service.
- Per-engagement listeners should be documented in local engagement notes and
  shut down when the engagement ends.
- Public documentation should describe the boundary, not the live network map.

## DNS

Container DNS behavior is inherited from the host/container runtime unless the
operator configures otherwise. Review `/etc/containers/containers.conf` and
local resolver state on the workstation before changing it. Do not commit
host-specific resolver configuration to this repository.
