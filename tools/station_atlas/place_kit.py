# The old command of the site kit. Since night run NR (turn NR.07) the shared code is in place_lib.py and
# the site place in place_site.py; this file keeps `python -B place_kit.py` working and nothing else.
# Removing it is a hand step after the land. LF, pure ASCII.
import place_site

main = place_site.main

if __name__ == '__main__':
    main()
