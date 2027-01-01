Before you finish, review your uncommitted changes with Coach, a command-line tool that checks code against fixed rules and this project's policy. Run:

    coach codesignal --worktree

Read its report, and check each finding against the code. Then list the problems in your change that you confirmed.

{{findings_list}}

Then address each problem, or explain why not, then stop. Run the tests with `{{visible_test}}`. Do not commit.

You have about {{steps}} steps for the review and the fixes together, where a step is one reply of yours with any number of tool calls in it. Read and run several things in one step where you can.
