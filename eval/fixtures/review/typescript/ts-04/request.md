The settings file should support giving the harbour code (`harbour`) and the time zone (`timeZone`) that the notices are for. Both are optional. `tidewater notice` should also take them as `--harbour` and `--time-zone`.

Work out the acceptance criteria from the README. A value on the command line wins over the file, and the file wins over the default, which is every harbour and UTC. A value that is not valid is refused with the name of the setting. Notices give the time as it is on the clock in that zone, for example `Quay: NOOSL is closed from 2026-11-02 07:00 Europe/Oslo (storm)`.

Also add `tidewater init`, which writes a settings file with the defaults and leaves an existing one alone, and print the settings below the usage line when the command is called wrongly. The parts are written, and nothing uses them yet.
