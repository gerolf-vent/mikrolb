# Upgrade

## v0.1.3

### Security: Reject rule did not cover SNAT IPs ([GHSA-rcrj-q3p4-r379](https://github.com/gerolf-vent/mikrolb/security/advisories/GHSA-rcrj-q3p4-r379), CVSS 5.3 Medium)

The `input` chain reject rule in the RouterOS backend only matched load balancer IPs (address list `mikrolb-lb-ips`). SNAT-only IPs are assigned to the router as well, but were not covered by the rule. Services running on the router itself (e.g. SSH, WinBox or DNS) were reachable on SNAT-only IPs from pools with `advertise: true`, unless other firewall rules blocked them.

**Action:** No manual step required. Just upgrade the controller and an additional reject rule (`mikrolb: reject unmatched advertised IP ports`) will be added directly before the existing one automatically.

### RouterOS 7.24 compatibility

Since RouterOS 7.24 (first in 7.24beta1), the router returns the read-only properties `preferred` and `valid` (lifetimes) for static IPv6 addresses as well. Older MikroLB versions treated these as differences from the desired state and tried to remove them on every reconcile. On these RouterOS versions, advertising IPv6 addresses failed and the affected `IPAllocation`s were not programmed. MikroLB now ignores both properties. IPv4 addresses are not affected.

If you run RouterOS 7.24 or newer with IPv6 pools that have `advertise: true`, upgrade to this version.

## v0.1.2

> [!CAUTION]
> There are important security fixes in this release. An urgent upgrade is highly recommended.

### Security: Forward chain accepted all traffic ([GHSA-vf4f-5fwv-vchh](https://github.com/gerolf-vent/mikrolb/security/advisories/GHSA-vf4f-5fwv-vchh), CVSS 7.2 High)

The mangle rule in the RouterOS backend was missing the destination address-list filter, causing it to mark every forwarded connection, not just those addressed to a load balancer IP, with the `mikrolb-lb-connection` connection mark. Because the `forward` chain accept rule trusts this mark, the firewall accepted all forwarded traffic instead of only traffic destined for load balancer IPs, effectively disabling the intended traffic restriction.

**Action:** Upgrade to this version and let the controller reconcile; the existing rule on the router is patched automatically.

## v0.1.1

MikroLB now supports gratuitous advertisements when assigning ip addresses to interfaces. This requires the policies `sniff` and `test` to be granted to the `mikrolb` group and the traffic generator to be enabled on the router. 

```sh
/user/group/set mikrolb policy="read,write,rest-api,api,sniff,test"
/system/device-mode/update traffic-gen=yes
```

You have to reset your RouterOS device after updating the device mode to make the change effective. Run `/system/device-mode/print` to see whether the update worked.

If one of the required policies is missing or the traffic generator is disabled, no gratuitous advertisements will be emitted (without any error).
