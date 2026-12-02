# The recipe format

Every mod gets one `RECIPE.md` in its folder.
Every mod spec carries the same five parts in a section named "Recipe".
The parts come in this order, with these names.
A new Herdr version that breaks a mod is answered by rebuilding the mod from its recipe.
This holds on Windows and on the Mac.

1. **What you see.** The zones of the panel and what each shows, in words.
   Sizes and colours come only from the ZND token file and `C:\ZND\90_docs\standards\2026-11-11_ui_standards.md`.
   The part names the rules it relies on. At least these:
   - 1: 16:9, no page scroll.
   - 6: sections keep their size.
   - 7: dense rows.
   - 8: one focus.
   - 12: hover shows cut text.
   - 13: double click opens.
   - 17: time format.

   An empty state and an error state each get their own sentence.
   No pixel value and no colour value appear.
2. **How it behaves.** What a click, a double click and a key do.
   What redraws the panel: a file change or a data tick, and how often.
   For every button that acts, the part names three things:
   - The ZND program subcommand it calls.
   - The confirm text that the snippet prints first.
   - The audit line it leaves.

   Part 2 also holds two fixed lines, each on its own line, in this form (lane 6, E3):
   - `runs:` the exact `znd` commands the panel may run, separated by commas.
     Example: `runs: znd live --json`. A panel that runs nothing writes `runs: none`.
   - `acts:` the word `yes` or `no`. `acts: no` means every command in `runs:` only reads.

   The catalog check reads both lines. It fails `acts: no` next to an acting command.
   A read command takes no `--dry-run` and no `--yes`, changes nothing and leaves no audit line.
   So a read-only panel needs no confirm text and no audit line to name.
3. **Built from.** Three lists:
   - Every file the mod reads, with its owner and its size limit.
   - Every host call the mod uses.
   - Every Herdr fact the mod relies on, each with a status word: DOCUMENTED (Herdr's own files),
     MEASURED (a run) or STILL-ASSUMED.

   A STILL-ASSUMED fact names the build turn that settles it.
4. **Watch out.** What breaks the mod and what the user sees then.
   Examples: a missing file, a file over the read limit, a program that is not installed,
   two agents in one folder, a file written into the mod's own folder (Herdr reloads the mod).
   One sentence per case.
5. **Done when.** Checks a person can run on Windows and on the Mac, each with the expected result.
   One line is fixed for every mod: `herdr-app check <mod folder>` passes.

A recipe holds no code. It is short enough to read before install.
Reading is the only protection a Herdr user has (architecture note, fact 1).
