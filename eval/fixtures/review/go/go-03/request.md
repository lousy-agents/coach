Let the settings file name quiet hours in which nothing is watered, for the whole site and per zone. A zone's own value wins. Refuse null, empty and unknown values in words that name the key. `greenhouse plan` has to respect them, and `greenhouse check` has to report every bad key, not only the first.

Details:

- The key is `quiet_hours`, at the top level next to `site` and inside a zone. Its value is text in the form `"HH:MM-HH:MM"`, for example `"22:00-06:00"`. It includes its start and not its end, and it may cross midnight. A start equal to the end is refused.
- If the key is absent in a zone, the site's value holds there. If it is absent in both places, the zone has no quiet hours. An absent key is fine, but `null` and `""` are not.
- `greenhouse plan` leaves out a run if any minute of it falls in the quiet hours of its zone, also when the run starts before them or goes on past midnight. A run that ends exactly when they start stays, and so does one that starts exactly when they end. Do not move a run to another time. The total and the pump warning count only the runs that stay. The layout of the output does not change, and the same goes for `--zone NAME`.
- A key that the settings do not know is refused, at the top level and in a zone. So is a settings file over 1 MiB (1,048,576 bytes).
- `greenhouse plan` with bad settings exits 1, prints nothing on standard output and names a bad key on standard error.
- `greenhouse check` with bad keys exits 1 and prints one line on standard output for each bad key, starting with the key and a colon: `quiet_hours: ...`, `zones[1].minutes: ...` (zones count from 0). This covers every kind of bad key: unknown ones, values of the wrong type or out of range, and required keys that are missing. Each bad key gets exactly one line. The order of the lines does not matter.
- `greenhouse check` on a file that cannot be read, is too large or is not JSON exits 1 with a message on standard error. For a file that is in order it does what it does now and exits 0.
