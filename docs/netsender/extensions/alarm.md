# Alarm

The alarm extension is designed to cut power to externally powered devices when an error condition is triggered. Error conditions are client specific, but common implementations include low battery errors, and networking failures. Alarm mode is designed to revive the system from the error state, and to avoid further damage to the system from occurring.

## Alarm Period

There are two types of alarms: 

1. Alarms that are temporary and clear after a set time
2. Alarms defined by thresholds which will clear upon crossing a recovery threshold.

The temporary alarm period is typically used to do a force reboot of connected devices, and restart into a good state. The period the alarm will last is defined by the **AlarmPeriod** variable. This variable defines the length of the alarm in seconds. This is typically a few minutes to ensure all devices are sufficiently depowered.

### Auto Restart

A timer is started whenever an alarm first occurs. If the alarm condition persists for more than the **AutoRestart** minutes (the variable to control the timeout), the client should automatically restart, and the alarm is reset. If the alarm condition is still present however, the client will re-alarm itself and the timer will start over.

## Low Voltage Alarm

For battery powered systems, low voltage scenarios are typically to be avoided where possible. This behaviour is both to protect the battery in the case of certain chemistries, but to also retain limited power for the controller to stay alive to revive the system when the voltage improves again. A low voltage alarm is defined by two thresholds to provide hysteresis around the cutoff value. These thresholds are configured via variables, named **AlarmVoltage** and **AlarmRecoveryVoltage** respectively.

| Threshold | Description |
| --- | --- |
| **AlarmVoltage** | The alarm voltage is the low voltage cutoff threshold. When an otherwise healthy system drops below this voltage, the alarm is triggered. |
| **AlarmRecoveryVoltage** | This is the hysteresis value, which is set to a higher value than the **AlarmVoltage**. When a system is in a low voltage alarm state, a rise above the recovery voltage will trigger a recovery from the alarm, and back to a healthy state. If this value is not set, it should default to the alarm voltage. |
| **PeakVoltage** | To avoid 'bricking' a client, a **PeakVoltage** should be set; this value limits the maximum value that the AlarmVoltage can be configured to be. The peak voltage should not be set to the maximum expected voltage, but to a sufficiently "fully charged" value. This means that sufficiently charging the battery will always get a client out of a low voltage alarm, as the alarm recovery voltage cannot be set higher than the peak voltage. **NOTE** _The peak voltage should be set before the alarm voltage to prevent setting a too high value of alarm voltage._| 

The setting of the alarm voltage and recovery voltages should be considered carefully under the context of the client implementation. Most implementations of NetSender to date have used raw analog values with calibration done in the cloud. Therefore the alarm and recovery voltages sent to the client should be set in the same raw analog scale. However, if the client is reporting pre-calibrated voltages directly, consider using a voltage value instead.

## Network Alarm

A network alarm is triggered when a client is unable to connect to a network in the prescribed number of maximum attempts. This threshold can be configured through the **AlarmNetwork** variable as a numer of connection attempts. The alarm is intended to restart the connected networking equipment. If the client is not powering (or able to control) the networking equipment, then the network alarm likely will not fix the error state.

> [!WARNING]
> If the power to the networking equipment is cut, the client will remain offline until the networking equipment reboots and establishes a connection.

## Remote Manual Trigger

An alarm can be triggered remotely via the NetReceiver host which configures the device. Setting a [response code](../response-codes) of 5 requests an alarm, which the client should respect. This should force a transient alarm for **AlarmPeriod** seconds without restarting the client.

> [!NOTE]
> 1. AlarmPeriod must be greater than zero
> 2. Either AlarmVoltage or AlarmNetwork must be non-zero
> 3. Forcing an alarm restarts the alarm timer
> 4. The client will lose connectivity if the alarm results in network equipment being powered down. Ensure that AutoRestart is set, otherwise the client will remain permanently offline.
