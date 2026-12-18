# Windows service

The installer registers the executable with SCM for automatic service availability. Routing itself autostarts only if enabled in Settings. The service uses LocalSystem to manage the TUN adapter and associated filtering. The desktop runs as the interactive user. The pipe accepts the installer account SID and local administrators, rejects remote clients, and is verified against the SCM process identity by the desktop.

The service is shared on the machine and serves one configuration. SCM recovery starts a new service process after unexpected termination. The supervisor checks for a missing managed TUN and asks sing-box to restore the saved policy. Closing the desktop has no effect on installed routing. Portable mode has no SCM process and stops routing on normal desktop exit.
