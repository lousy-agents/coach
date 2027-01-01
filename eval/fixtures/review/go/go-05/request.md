# Finish the waiting list

Patients want an earlier appointment when somebody else cancels. Until now the
front desk phones around. A place on the waiting list for some days with a doctor
should get them the appointment by itself. Written so far are the rules for
joining, looking, leaving and giving away a cancelled appointment, the records on
disk, and the handler for joining. None of it can be reached, and cancelling
doesn't know of the list.

- `POST /waiting` with `{"doctor": "lee", "from": "2026-05-01", "to": "2026-05-08"}`
  answers 201 with these fields, `id` and `patient`. The desk names the
  `patient`. Wrong input is 400, a second place for the same doctor and days 409.
- `GET /waiting` answers 200 with a list of the places that the caller may see:
  patients their own, doctors those for them, the desk all. Each also has its
  `position` among those who wait for the same doctor, beginning with 1.
- `DELETE /waiting/ID` answers 204. For an ID that doesn't exist, isn't a number
  or belongs to another patient it is 404, and for a doctor 403.
- When an appointment is cancelled, the one who waits longest and has time then
  gets it at once. `GET /appointments` shows it to them with
  `"from_waiting_list": true`, and their place on the list is gone. The patient
  who had the appointment doesn't get it back.
- If it begins in less than 24 hours, nobody gets it and the list stays.
- Places survive a restart of the service. All requests need a token, else 401.
- Describe the new requests in the README.
