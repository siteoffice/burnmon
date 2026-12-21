ZND cockpit for Herdr on Windows: read this first
=================================================

This folder holds a layout, panels, themes and world scenes for the Herdr app, and znd.exe, the program that the
panels run. Herdr itself is not in it: it is a program of its own, with its own maker.

  install.ps1    puts everything in place
  znd.exe        the program that the panels start
  herdr-app\     the layout, panels, themes, skins and scenes
  CHANGELOG.md   what is new and what is known and not fixed

You need
--------

- The Herdr app for Windows. Built and used with version 0.1.21. Start it once before you install.
- For the full picture: BurnMon Dev (burnmon-dev.exe, in the other Windows zip of this release). It writes the
  numbers that several panels show. Without it those panels say that the source is missing.
- For the Browser panel: Google Chrome. For previews and the control of the page by Claude Code also Node.js.

To install
----------

1. Unzip the download to a folder of its own.
2. Close every Herdr window.
3. Open PowerShell in the unzipped folder and look first:

   powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1 -DryRun

4. Then install:

   powershell -NoProfile -ExecutionPolicy Bypass -File .\install.ps1

5. Start Herdr and press Ctrl+Shift+L until the ZND cockpit shows.

The files go to %USERPROFILE%\.config\herdr-app and znd.exe goes to %LOCALAPPDATA%\Programs\znd. The installer adds that
folder to the PATH of your user; -NoPath leaves the PATH alone. Your own layouts, panels and settings stay. A file with the
same name is first copied to %USERPROFILE%\.config\herdr-app\znd-old.

znd.exe is not signed in this release, so Windows may show a warning. What it shows on a fresh download is not tested.

To go back
----------

Press Ctrl+Shift+L in Herdr to pick another layout. Nothing of ZND runs then, and the files may stay.

Good to know
------------

- The panels Plan, Hub pass and Run read planning files that ZND itself uses. Without such files they have nothing to show.
- znd.exe makes no network call, with one exception: the browser commands (see CHANGELOG.md, Known limits).
- Mac: built, not tested. Academy: coming (January 2027).

More: https://github.com/siteoffice/burnmon
