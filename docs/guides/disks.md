# Disks

The disks page (`4`) lists the disks of all pools, with the values that mean the same for all kinds of disks:
temperature, health, bad sectors, wear, bytes written, hours of use. Each disk is listed once, also a disk with a
partition in each of several pools. Below the list, the page shows the details of the selected disk: what it is, its
health, and all its SMART attributes. `b` groups the disks by kind (hard disk or SSD), by pool, or not at all.

The devices of a pool on the pools page show the same temperature and health. There, a click on the name of a
device, its SMART health or its temperature shows its disk on the disks page. `Enter` shows the first disk of the
pool; it needs the rule for disk health, and works once the SMART values have been read.

## Temperatures

zfs-file-history reads the temperatures from the kernel (hwmon). The kernel reports them for NVMe disks, and for
SATA disks once the kernel module `drivetemp` is loaded:

```shell
sudo modprobe drivetemp
```

This lasts until the next reboot. To load it at every boot:

```shell
echo drivetemp | sudo tee /etc/modules-load.d/drivetemp.conf
```

Reading the temperature of a hard disk may keep it from spinning down. So zfs-file-history reads a hard disk only
while it is busy anyway (its reads or writes changed within the last 90 seconds), and shows the last value of an idle
one in gray. `t`, or a click on the temperature, reads all disks now, also idle ones.

While the pools page or the disks page shows the temperatures, it checks them every 10 seconds; for the alerts,
zfs-file-history checks them each time it reads the status of the pools. Either way, a disk is read at most every 30
seconds, and an idle hard disk only with `t` or a click. An alert comes up when a disk reaches the
critical temperature its sensor reports.

## SMART

The SMART values come from `smartctl`, which only root may run. With the
[rule for disk health](../configuration/permissions.md#sudoers-rules), zfs-file-history reads them with sudo, without
a password: once an hour in the background, every 10 minutes while they are shown, and with `s`. It never wakes a
sleeping disk (`smartctl -n standby`): such a disk keeps its last values.

Without the rule, the health of a disk shows `?`, and the bottom of the list says "SMART needs root: allow". A click
there offers to install the rule.

A disk has a problem when its health check fails, when an ATA attribute is at or below its threshold, when an
important one (e.g. reallocated or pending sectors) is not zero, when an NVMe disk reports a critical warning, media
errors or 90 % wear, or when a SCSI disk reports defects or uncorrected errors. The problem
shows as an alert, on the devices of its pool, and in the details of the disk.
