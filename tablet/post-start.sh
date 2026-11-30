#!/bin/sh
# rmdict: start the offline dictionary with xovi (transient unit, gone after reboot like xovi itself)
systemctl stop rmdict 2>/dev/null
systemctl reset-failed rmdict 2>/dev/null
systemd-run --unit=rmdict --property=Restart=on-failure /home/root/rmdict/rmdict >/dev/null 2>&1
