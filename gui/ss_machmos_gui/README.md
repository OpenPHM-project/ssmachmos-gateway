# ss_machmos_gui

A new Flutter project.

# SS MachMoS GUI

The graphical app for the SS MachMoS gateway. With it you can pair sensors,
change their settings, set the gateway's login and cloud address, and read the
gateway's logs.

The app is only a window onto the gateway. The gateway is a separate program
that runs in the background and talks to the sensors over Bluetooth, so **the
app must run on the same machine as the gateway**.

## What the app does

- **Sensors**: pair new sensors, then change a sensor's name, wake-up interval
  and measurement settings, or forget it.
- **Gateway**: set the gateway ID, password and HTTP endpoint (the cloud
  address).
- **Logs**: watch what the gateway is doing.
- **Help**: explains each setting inside the app.

## What you need

- Linux, on the same machine as the gateway
- [Flutter](https://docs.flutter.dev/get-started/install) 3.27 or newer with
  Linux desktop support (run `flutter doctor` to check)
- The gateway built and installed. See the Setup section in the
  [main README](../../README.md).

## Run the app

1. Start the gateway if it is not already running:

   ```sh
   ssmachmos serve
   ```

   You can also start it from the app with the **Start Server** button.

2. From the root of the repository, go to the app folder and download its
   dependencies:

   ```sh
   cd gui/ss_machmos_gui
   flutter pub get
   ```

3. Run the app:

   ```sh
   flutter run -d linux
   ```

## If something looks wrong

- **"No sensors currently paired with the Gateway"**: this is normal on a new
  setup. Turn on **Discover Sensors** to pair one.
- **Nothing shows up in the app**: check that the gateway is running on this
  machine. Use `ssmachmos serve` or the **Start Server** button.
- **`flutter run` cannot find a Linux device**: run `flutter doctor` and fix
  anything it reports about Linux desktop support.
