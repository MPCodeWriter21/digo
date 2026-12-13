Output tmp/media/out/scratch-system.mp4
Set Shell powershell
Set Width 1600
Set Theme { "background": "#002b36", "foreground": "#c9d1d9" }
Set Height 900
Set FontSize 18
Set Padding 0
Set Margin 0
Set CursorBlink false
Set TypingSpeed 20ms
Env TZ UTC

Hide
Type "Q:/digo.exe --config Q:/config/solarized-dark.toml Q:/_demo"
Enter
Sleep 2s
Show
Wait+Screen /Explorer/
Sleep 500ms
Type "7"
Sleep 5s
Screenshot docs/assets/screenshots/system-solarized-dark.png
Type "q"
Sleep 300ms
