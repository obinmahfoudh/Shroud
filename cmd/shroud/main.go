package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"time"

	"shroud/internal/manager"

	"github.com/gogpu/systray"
)

// Embedding icons directly into the executable binary

//go:embed assets/TrayIcon.png
var icon []byte

func main() {
	// Context for stopping the background polling loop
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mngr := manager.NewManager(3 * time.Second)

	// Instantiate system tray
	tray := systray.New()

	// Instantiate new menu for tray
	menu := systray.NewMenu()

	// Status header to show which client is open if any
	clientLabel := menu.Add("Client: None", func() {})
	clientLabel.SetDisabled(true)
	menu.AddSeparator()
	// Callback to change active client label
	mngr.SetOnClientChange(func(name string) {
		clientLabel.SetLabel("Client: " + name)
	})

	// Start the polling loop in a background goroutine
	go mngr.Start(ctx)

	// Keep references so we can toggle them like radio buttons
	var onlineItem, offlineItem, mobileItem, dndItem *systray.MenuItem
	enabled := true
	currentTarget := "offline"
	// Helper function to
	setChecked := func(active string) {
		onlineItem.SetChecked(active == "chat")
		offlineItem.SetChecked(active == "offline")
		mobileItem.SetChecked(active == "mobile")
		dndItem.SetChecked(active == "dnd")
	}

	// Active / Paused toggle
	var toggleItem *systray.MenuItem
	toggleItem = menu.Add("Active", func() {
		enabled = !enabled
		toggleItem.SetChecked(enabled)
		mngr.SetEnabled(enabled)

		if enabled {
			toggleItem.SetLabel("Active")
			setChecked(currentTarget)
		} else {
			toggleItem.SetLabel("Paused")
			onlineItem.SetChecked(false)
			offlineItem.SetChecked(false)
			mobileItem.SetChecked(false)
			dndItem.SetChecked(false)
		}

		log.Printf("[UI] Shroud active: %v", enabled)
	})

	menu.AddSeparator()

	// Status options
	onlineItem = menu.AddCheckbox("Online", false, func() {
		if !enabled {
			return
		}
		currentTarget = "chat"
		log.Println("[UI] Set state: Online")
		setChecked("chat")
		mngr.SetTargetPresence("chat")
	})

	offlineItem = menu.AddCheckbox("Offline", true, func() {
		if !enabled {
			return
		}
		currentTarget = "offline"
		log.Println("[UI] Set state: Offline")
		setChecked("offline")
		mngr.SetTargetPresence("offline")
	})

	mobileItem = menu.AddCheckbox("Mobile", false, func() {
		if !enabled {
			return
		}
		currentTarget = "mobile"
		log.Println("[UI] Set state: Mobile")
		setChecked("mobile")
		mngr.SetTargetPresence("mobile")
	})

	menu.AddSeparator()

	menu.Add("Quit Shroud", func() {
		log.Println("[UI] Quitting Shroud...")
		cancel()      // Stop process monitor goroutine
		tray.Remove() // Remove tray icon from OS menu bar
	})

	// Set tray icons
	tray.SetTemplateIcon(icon).
		SetTooltip("Shroud - LCU Presence Manager").
		SetMenu(menu)

	tray.Show()

	log.Println("[Shroud] Running in system tray. Click tray icon for menu.")

	// Run the gogpu event loop (Blocks main thread until tray.Remove() is called so we dont need to run it in a loop)
	if err := tray.Run(); err != nil {
		fmt.Println("[Shroud] Tray Run error:", err)
	}
}
