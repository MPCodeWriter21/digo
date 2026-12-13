Output tmp/media/out/scratch-settings.mp4
Set Shell powershell
Set Width 1600
Set Theme { "background": "#eff1f5", "foreground": "#c9d1d9" }
Set Height 900
Set FontSize 18
Set Padding 0
Set Margin 0
Set CursorBlink false
Set TypingSpeed 20ms
Env TZ UTC

Hide
Type "Q:/digo.exe --config Q:/config/digo-light.toml Q:/_demo"
Enter
Sleep 2s
Show
Wait+Screen /Explorer/
Sleep 500ms
Type "6"
Sleep 700ms
Enter
Sleep 1s
Type "j"
Sleep 700ms
Type "j"
Sleep 1s
Screenshot docs/assets/screenshots/settings-theme-picker.png
Escape
Sleep 300ms
Type "q"
Sleep 300ms
