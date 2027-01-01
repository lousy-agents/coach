# rotakeeper

Looks after on-call rotas at a rota service.

`node src/commands/main.ts show <rota>` prints the shifts of a rota.

A shift is on for the people who carry it from `start` to `end`. One that is `paused` calls nobody.

## Settings

| Variable | Meaning |
| --- | --- |
| `ROTA_SERVICE` | The address of the service, such as `https://rota.example` |
| `ROTA_TOKEN` | The token to sign in with |

## The service

| Call | Meaning |
| --- | --- |
| `GET /rotas/<rota>/shifts?page=<n>` | `{ "shifts": [...], "next": 2 }`, a page of shifts. `next` is absent on the last page |
| `POST /rotas/<rota>/shifts` | Makes the shift in the body. 201, with its address in `location` |

A page is counted from 1. The service answers 401 to a wrong token, 422 with a reason to a shift that it does not accept, and 429 when it is asked too often.

Exit status: 0 when it worked, 1 when it did not, 2 when the command was called wrongly.
