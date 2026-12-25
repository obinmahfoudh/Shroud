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

//go:embed assets/images/ShroudLight.png
var lightData []byte

//go:embed assets/images/ShroudDark.png
var darkData []byte

func main() {
	// Context for stopping the background polling loop
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mngr := manager.NewManager(3 * time.Second)

	// Start the polling loop in a background goroutine
	go mngr.Start(ctx)

	// Instantiate system tray
	tray := systray.New()

	// Instantiate new menu for tray
	menu := systray.NewMenu()

	// Status header to show which client is open if any
	clientLabel := menu.Add("Client: None", func() {})
	clientLabel.SetDisabled(true)
	menu.AddSeparator()

	// Keep references so we can toggle them like radio buttons
	var onlineItem, offlineItem, mobileItem *systray.MenuItem

	setChecked := func(active string) {
		onlineItem.SetChecked(active == "chat")
		offlineItem.SetChecked(active == "offline")
		mobileItem.SetChecked(active == "mobile")
	}

	onlineItem = menu.AddCheckbox("Online", false, func() {
		log.Println("[UI] Set state: Online")
		setChecked("chat")
		mngr.SetTargetPresence("chat")
		clientLabel.SetLabel("Client" + mngr.ActiveClientName())
	})

	offlineItem = menu.AddCheckbox("Offline", true, func() {
		log.Println("[UI] Set state: Offline")
		setChecked("offline")
		mngr.SetTargetPresence("offline")
		clientLabel.SetLabel("Client" + mngr.ActiveClientName())
	})

	mobileItem = menu.AddCheckbox("Mobile", false, func() {
		log.Println("[UI] Set state: Mobile")
		setChecked("mobile")
		mngr.SetTargetPresence("mobile")
		clientLabel.SetLabel("Client" + mngr.ActiveClientName())
	})

	menu.AddSeparator()

	menu.Add("Quit Shroud", func() {
		log.Println("[UI] Quitting Shroud...")
		cancel()      // Stop process monitor goroutine
		tray.Remove() // Remove tray icon from OS menu bar
	})

	// Set tray icons
	tray.SetIcon(lightData).
		SetDarkModeIcon(darkData).
		SetTooltip("Shroud - LCU Presence Manager").
		SetMenu(menu)

	tray.Show()

	log.Println("[Shroud] Running in system tray. Click tray icon for menu.")

	// Run the gogpu event loop (Blocks main thread until tray.Remove() is called so we dont need to run it in a loop)
	if err := tray.Run(); err != nil {
		fmt.Println("[Shroud] Tray Run error:", err)
	}
}
