# Extensions

Extensions are features that are commonly added to NetSender clients. They are not strictly part of the NetSender interface (at the time of writing), however keeping the same interface for extensions can help define expected behaviour for new implementations.

## Current Extensions

There are a few extensions that are currently implemented by diferent clients, they are shown in the table below.

| Extension Name | Description |
| --- | --- |
| **[Alarm](./alarm)** | Triggers on error conditions, and typically cuts power to externally controlled devices. The alarm is used to recover from an error state such as low battery, networking issues, etc... |
