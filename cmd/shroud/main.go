package main

import (
	"context"
	_ "embed"
	"log"
	"time"

	"shroud/internal/manager"

	"fyne.io/systray"
)

// Embedding icons directly into the executable binary

//go:embed assets/TrayIcon.png
var icon []byte

func main() {
	// Start the system tray
	systray.Run(onReady, onExit)
}

func onReady() {
	// Sets up the context and manager with a polling time argument
	ctx, cancel := context.WithCancel(context.Background())
	mngr := manager.NewManager(3 * time.Second)

	// macOS template icon
	systray.SetTemplateIcon(icon, icon)
	// Tooltip
	systray.SetTooltip("Shroud - League Presence Manager")

	// Status header, shows what client is connected
	clientLabel := systray.AddMenuItem("Client: None", "Currently detected client")
	// Disable item so that its not clickable
	clientLabel.Disable()
	systray.AddSeparator()
	// Callback function to chang the label title
	mngr.SetOnClientChange(func(name string) {
		clientLabel.SetTitle("Client: " + name)
	})

	// Start the polling loop in the background
	go mngr.Start(ctx)

	// Enable / Pause toggle
	enabled := true
	toggleItem := systray.AddMenuItemCheckbox("Active", "Toggle Shroud on or off", true)
	systray.AddSeparator()

	// Status options
	onlineItem := systray.AddMenuItemCheckbox("Online", "Show as Online", false)
	offlineItem := systray.AddMenuItemCheckbox("Offline", "Show as Offline", true)
	mobileItem := systray.AddMenuItemCheckbox("Mobile", "Show as Mobile", false)

	systray.AddSeparator()
	quitItem := systray.AddMenuItem("Quit Shroud", "Quit Shroud")

	// Helper to update radio-style checkmarks
	setChecked := func(active string) {
		// Unchecks everything
		onlineItem.Uncheck()
		offlineItem.Uncheck()
		mobileItem.Uncheck()
		// Checks active state
		switch active {
		case "chat":
			onlineItem.Check()
		case "offline":
			offlineItem.Check()
		case "mobile":
			mobileItem.Check()
		}
	}

	// Listen for menu clicks in a background goroutine
	go func() {
		for {
			select {
			case <-toggleItem.ClickedCh:
				enabled = !enabled
				mngr.SetEnabled(enabled)
				if enabled {
					toggleItem.Check()
					onlineItem.Enable()
					offlineItem.Enable()
					mobileItem.Enable()
				} else {
					toggleItem.Uncheck()
					onlineItem.Disable()
					offlineItem.Disable()
					mobileItem.Disable()
				}
				log.Printf("[UI] Shroud active: %v", enabled)

			case <-onlineItem.ClickedCh:
				log.Println("[UI] Set state: Online")
				setChecked("chat")
				mngr.SetTargetPresence("chat")

			case <-offlineItem.ClickedCh:
				log.Println("[UI] Set state: Offline")
				setChecked("offline")
				mngr.SetTargetPresence("offline")

			case <-mobileItem.ClickedCh:
				log.Println("[UI] Set state: Mobile")
				setChecked("mobile")
				mngr.SetTargetPresence("mobile")

			case <-quitItem.ClickedCh:
				log.Println("[UI] Quitting Shroud...")
				cancel()
				systray.Quit()
				return
			}
		}
	}()
}

func onExit() {

}
