# clinicd

clinicd is the appointment book of a small clinic, as an HTTP service. Patients
book and cancel their own appointments, the front desk does it for everybody, and
doctors see who comes.

    clinicd [-listen 127.0.0.1:8080] [-config clinic.json] [-data appointments.json]

It prints `listening on http://...` when it is ready. The config file names the
doctors with their hours and the people with their tokens. Roles are patient,
doctor and desk:

    {"zone": "Europe/Paris",
     "doctors": [{"name": "lee", "weekdays": ["Monday"], "opens": "09:00", "closes": "12:30"}],
     "people": [{"name": "ada", "role": "patient", "token": "long-random-text"}]}

Every request needs the header `Authorization: Bearer TOKEN`.

| Request | Answer |
| --- | --- |
| `GET /slots?doctor=lee&date=2026-05-04` | the free times of a day, every 30 minutes |
| `POST /appointments` with `{"doctor", "start"}` | 201 and the new appointment; the desk adds `"patient"` |
| `GET /appointments` | the appointments of the patient or doctor, or all for the desk |
| `DELETE /appointments/ID` | 204; patients can cancel up to 24 hours before |

Times are written as `2026-05-04T09:30:00+02:00`. Errors are answered with a
fitting status and `{"error": "..."}`. Nobody learns about the appointments of
others: for them, an ID of somebody else doesn't exist.
