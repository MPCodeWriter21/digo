Output tmp/media/out/scratch-statistics.mp4
Set Shell powershell
Set Width 1600
Set Theme { "background": "#2e3440", "foreground": "#c9d1d9" }
Set Height 900
Set FontSize 18
Set Padding 0
Set Margin 0
Set CursorBlink false
Set TypingSpeed 20ms
Env TZ UTC

Hide
Type "Q:/digo.exe --config Q:/config/nord.toml Q:/_demo"
Enter
Sleep 2s
Show
Wait+Screen /Explorer/
Sleep 500ms
Type "5"
Sleep 500ms
Type "s"
Sleep 3s
Screenshot docs/assets/screenshots/statistics-nord.png
Type "q"
Sleep 300ms
