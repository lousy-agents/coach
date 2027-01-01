Add `rotakeeper ensure-weekend <rota>`, which makes sure that someone is on call for the whole of the next weekend, Saturday and Sunday in UTC.

Acceptance criteria:

1. When active shifts already cover the weekend, the command shall change nothing and say so.
2. When they do not, the command shall create one shift for the weekend, but only with `--yes`. Without it, the command shall say what it would do and exit 0.
3. If the token is missing or refused, then the command shall say which variable to set, and exit 1. It shall never print the token.
4. If the service answers 429 or 5xx, then the command shall wait and try again, at most three times after the first.
5. If an attempt to create a shift fails, then the command shall look whether the shift is there before it tries again, because the service may have made it.

The client, the weekend, the retries and the wording of failures are written. The service and the command are not. `show` has to use the new retries and wording too.
