# Running Apothikarios regularly

Apothikarios only acts when it runs, so `apothikarios state maintain` has to run regularly: each execution does whatever has become due since the previous one (see [Introduction](introduction.md#how-apothikarios-runs)). How often it runs bounds how punctual the schedules of the configuration are: with executions every 15 minutes, an update scheduled for 06:10 happens at 06:15 at the latest.

Apothikarios can set up a systemd timer for that by itself. A systemd timer is an option, not an obligation: cron, a container scheduler or any other scheduler works too.

## The execution schedule

`execution_schedule` says how often Apothikarios runs from its systemd timer. It is a [schedule](schedules-and-retention.md#schedules), like the other schedules of the configuration, and it is optional: without it, there is no timer.

```yaml
api:
  url: "http://localhost:8080"
execution_schedule:
  weekday: "*"
  hour: "*"
  minute: "*/15"
```

## The units

The timer is made of two systemd units:

- `apothikarios.service`, of type `oneshot`, which runs `/usr/bin/apothikarios state maintain` as the user that installed it: root for the system units, and the user itself for user units. It sets `APOTHIKARIOS_CONFIG` to the absolute path of the configuration file used when the timer was installed, so the timer always uses that file, even when it is not in the default location. When the state file is in its default location, the service also sets `StateDirectory=apothikarios`, so that systemd creates that directory with the right owner.
- `apothikarios.timer`, which starts the service at the times of `execution_schedule`, written as an `OnCalendar` expression with each field as an explicit list of values, and with `Persistent=true`: an execution that the timer missed while the machine was off runs as soon as it starts.

systemd reads `OnCalendar` in local time, as Apothikarios reads its schedules. systemd never starts the service while it is still running, and the lock of Apothikarios protects against executions started in any other way.

Where the units are written depends on the user:

| User | Units | Managed with |
| ---- | ----- | ------------ |
| root | `/etc/systemd/system/` | `systemctl` |
| any other | `$XDG_CONFIG_HOME/systemd/user/`, which is `~/.config/systemd/user/` by default | `systemctl --user` |

## timer show

`apothikarios timer show` prints both units, as Apothikarios would write them, each preceded by the path where it goes, so that you can set up the timer by hand:

```console
$ apothikarios timer show
# /etc/systemd/system/apothikarios.service
# Written by Apothikarios, which keeps it up to date (timer install).
[Unit]
Description=Apothikarios: bring aptly to the state of its configuration

[Service]
Type=oneshot
ExecStart=/usr/bin/apothikarios state maintain
Environment="APOTHIKARIOS_CONFIG=/etc/apothikarios/config.yaml"
StateDirectory=apothikarios
# /etc/systemd/system/apothikarios.timer
# Written by Apothikarios, which keeps it up to date (timer install).
[Unit]
Description=Run Apothikarios at the times of its execution_schedule

[Timer]
OnCalendar=Mon,Tue,Wed,Thu,Fri,Sat,Sun *-*-* 00,01,02,03,04,05,06,07,08,09,10,11,12,13,14,15,16,17,18,19,20,21,22,23:00,15,30,45:00
Persistent=true

[Install]
WantedBy=timers.target
```

## timer install

`apothikarios timer install` writes both units, reloads systemd, and enables and starts the timer. With `--dry-run`, it prints the units and installs nothing.

```console
$ apothikarios timer install
...
the units have been installed
$ systemctl list-timers apothikarios.timer
```

Without `execution_schedule` in the configuration, both `timer show` and `timer install` end with an error: there is no frequency to give the timer.

### Users other than root

A user timer only runs while its user has a session open, unless lingering is enabled for that user. When `timer show` or `timer install` runs for a user other than root without lingering, it warns about it. Apothikarios does not enable lingering by itself; root enables it with:

```sh
loginctl enable-linger <user>
```

Then check the timer with `systemctl --user list-timers apothikarios.timer`, and its executions with `journalctl --user -u apothikarios.service`.

## Keeping the timer up to date

On each execution, `state maintain` compares the installed units with the configuration:

- If `execution_schedule` changed, it rewrites the timer and reloads systemd.
- If `execution_schedule` was removed, it disables the timer and removes both units.

It only does so when its configuration is the file that the installed service names in `APOTHIKARIOS_CONFIG`. When you run `state maintain` by hand with another file, for example with `--config`, the units are left as they are, and its report says `timer: other configuration`.

Apothikarios manages the units named `apothikarios.service` and `apothikarios.timer` in the directory of the table above, whoever wrote them, including units written by hand after `timer show`. Any other unit that runs Apothikarios is your responsibility.

The timer is never stopped while you run a command by hand: if the timer starts an execution while another one is running, the lock rejects it, and the next execution does whatever was pending.

## Without systemd

From cron, run `state maintain` as the user that owns the configuration, which has to be able to read and write it (see [Configuration](configuration.md#where-the-file-is-stored)):

```text
*/15 * * * * /usr/bin/apothikarios state maintain
```

From a container, run the same command from the scheduler of your platform, such as a Kubernetes `CronJob`, with the configuration file mounted at its default location or named by `APOTHIKARIOS_CONFIG`, and the state file on a volume that persists between executions. systemd can also run the container: [the example with Quadlet](quadlet.md) installs aptly and Apothikarios that way.

Mount the configuration file with write permission, and make sure that the user of the container can read and write it: although Apothikarios never changes it, a file on a read-only mount is an error (see [Configuration](configuration.md#where-the-file-is-stored)). Kubernetes mounts ConfigMaps and Secrets read-only, so a configuration stored in one of them has to be copied to a writable volume first, for example from an init container.

Without a terminal, Apothikarios counts the execution as scheduled: a rejection by the lock ends with exit code `0`, and resources missing from the configuration are only reported, never removed. Its logs go to standard output, where cron, journald or the container platform collect them. `execution_schedule` is not needed in these cases.
