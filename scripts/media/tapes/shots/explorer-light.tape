Output tmp/media/out/scratch-explorer-light.mp4
Set Shell powershell
Set Width 1600
Set Theme { "background": "#f7f9fc", "foreground": "#c9d1d9" }
Set Height 900
Set FontSize 18
Set Padding 0
Set Margin 0
Set CursorBlink false
Set TypingSpeed 20ms
Env TZ UTC

Hide
Type "Q:/digo.exe --config Q:/config/digo-light.toml Q:/_demo/projects/aurora"
Enter
Sleep 2s
Show
Wait+Screen /Explorer/
Sleep 1s
Type "G"
Sleep 500ms
Type "z"
Sleep 2s
Screenshot docs/assets/screenshots/explorer-digo-light.png
Type "q"
Sleep 300ms
