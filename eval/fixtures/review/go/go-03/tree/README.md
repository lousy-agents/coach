# greenhouse

Plans one day of watering from a JSON settings file.

    greenhouse plan  --settings site.json [--zone NAME]
    greenhouse check --settings site.json

A settings file:

    {
      "site": "north house",
      "pump_litres_per_minute": 30,
      "zones": [
        {"name": "tomatoes", "litres_per_minute": 4, "minutes": 20, "first": "05:30", "every_hours": 6}
      ]
    }

`pump_litres_per_minute` may be left out; the plan then does not compare the
flow with the pump. Every other key is required.

Exit status: 0 on success, 1 when the work could not be done, 2 for a wrong
command line.
