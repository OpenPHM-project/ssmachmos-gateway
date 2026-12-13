// Gateway tab: a form to set the gateway ID, password and HTTP endpoint,
// then save and test them.

import 'dart:async';

import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:ss_machmos_gui/connection.dart';
import 'package:ss_machmos_gui/utils.dart';

/// Shows the form with the gateway login and endpoint settings.
class GatewayView extends StatefulWidget {
  const GatewayView({super.key});

  /// Creates the state that holds the form values.
  @override
  State<GatewayView> createState() => _GatewayViewState();
}

/// Holds the form values for GatewayView and handles saving them.
class _GatewayViewState extends State<GatewayView> {
  // FormState is a flutter class
  // The key lets submitGateway ask the form to validate itself.
  final _formKey = GlobalKey<FormState>();

  // late because they need the context, so they are created in initState.
  late TextEditingController _idController;
  late TextEditingController _passwordController;
  late TextEditingController _httpController;

  /// Frees the text controllers when the screen is closed.
  @override
  void dispose() {
    _idController.dispose();
    _passwordController.dispose();
    _httpController.dispose();
    super.dispose();
  }

  /// Fills the form with the gateway values that are currently saved.
  @override
  void initState() {
    super.initState();
    // Default values on init state
    // read (not watch) is used because initState runs only once.
    Connection conn = context.read<Connection>();
    _idController = TextEditingController(text: conn.gateway.id);
    _passwordController = TextEditingController(text: conn.gateway.password);
    _httpController = TextEditingController(text: conn.gateway.httpEndpoint);
  }

  /// Sends one save command and waits for the backend's reply.
  /// Returns true if it worked. If it failed, shows [failureMessage] (only if the screen is still open).
  Future<bool> _save(void Function(ConnectionCallback callback) send,
      String failureMessage) {
    final reply = Completer<bool>();
    send((_, err) {
      // The reply can arrive after the screen is gone, and context can't be used then.
      if (err != null && mounted) {
        showMessage(failureMessage, context);
      }
      if (!reply.isCompleted) {
        reply.complete(err == null);
      }
      return true;
    });
    // Don't wait forever if the backend never answers (for example the connection dropped).
    return reply.future.timeout(const Duration(seconds: 5), onTimeout: () {
      if (mounted) {
        showMessage("$failureMessage: no answer from the gateway", context);
      }
      return false;
    });
  }

  /// Checks the form, saves each setting, and only then tests the gateway.
  Future<void> submitGateway() async {
    // validate() runs the validators below and shows their error messages.
    if (!_formKey.currentState!.validate()) {
      return;
    }
    Connection conn = context.read<Connection>();
    // Read the values now, because the user may edit the fields while we wait.
    final id = _idController.text;
    final password = _passwordController.text;
    final endpoint = _httpController.text.trim();

    // Form data is valid, send to backend.
    // Each setting is sent as its own request, one after the other, and each waits for the reply.
    // The success messages are turned off (see the commented-out code in the old version), so only failures are shown.
    var allSaved = true;
    if (!await _save((callback) => conn.setGatewayID(id, callback),
        "Failed to save Gateway ID")) {
      allSaved = false;
    }
    // The backend no longer sends the saved password, so the box starts empty.
    // An empty box means "keep the current password", so it is not sent.
    if (password.isNotEmpty) {
      if (!await _save((callback) => conn.setGatewayPassword(password, callback),
          "Failed to save Gateway Password")) {
        allSaved = false;
      }
    }
    if (!await _save((callback) => conn.setGatewayHttpEndpoint(endpoint, callback),
        "Failed to save Gateway HTTP Endpoint")) {
      allSaved = false;
    }

    // If a save failed its message is already shown, and testing now would test the old values.
    // The screen may also have been closed while we waited.
    if (!allSaved || !mounted) {
      return;
    }

    // Checks that the login and endpoint work, now that the new values are saved.
    conn.testGateway((_, err) {
      if (err != null) {
        print(err);
        if (mounted) {
          showMessage("Gateway invalid: $err", context);
        }
      }
      return false;
    });
  }

  /// Builds the form with the three fields and the Save button.
  @override
  Widget build(BuildContext context) {
    return Form(
      key: _formKey,
      child: Center(
        child: SizedBox(
          // 450 keeps the form narrow and easy to read in a wide window.
          width: 450,
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              TextFormField(
                  controller: _idController,
                  decoration: const InputDecoration(labelText: "Gateway ID"),
                  validator: (value) {
                    if (value == null || value.isEmpty) {
                      return "Missing gateway login ID";
                    }
                    return null;
                  }),
              const SizedBox(height: 10),
              TextFormField(
                  controller: _passwordController,
                  // Hide the password while typing.
                  obscureText: true,
                  // Off so the password is not kept in keyboard suggestions or changed by autocorrect.
                  enableSuggestions: false,
                  autocorrect: false,
                  // The backend doesn't send the saved password, so this starts empty.
                  // Leaving it empty keeps the current password.
                  decoration: const InputDecoration(
                      labelText: "Gateway password",
                      helperText: "Leave empty to keep the current password")),
              const SizedBox(height: 10),
              TextFormField(
                  controller: _httpController,
                  validator: (value) {
                    final endpoint = value?.trim() ?? "";
                    if (endpoint.isEmpty) {
                      return "Missing HTTP endpoint";
                    }
                    // Spaces would split the command sent to the backend.
                    final uri = Uri.tryParse(endpoint);
                    if (uri == null ||
                        endpoint.contains(RegExp(r'\s')) ||
                        (uri.scheme != "http" && uri.scheme != "https") ||
                        uri.host.isEmpty) {
                      return "Enter a full address starting with http:// or https://";
                    }
                    return null;
                  },
                  decoration: InputDecoration(
                      labelText: "HTTP Endpoint",
                      suffixIcon: IconButton(
                        icon: Icon(Icons.restore),
                        tooltip: "Restore http endpoint to default value",
                        onPressed: () {
                          // Replace endpoint with default
                          // Only fills the field. The user still has to press Save.
                          // This is the openMachMoS cloud address. If the default changes, change it here too.
                          _httpController.text =
                              "https://openphm.org/gateway_data";
                        },
                      ))),
              const SizedBox(height: 10),
              Align(
                alignment: Alignment.centerRight,
                // Save settings button
                child: TextButton(
                    onPressed: submitGateway, child: const Text("Save")),
              ),
            ],
          ),
        ),
      ),
    );
  }
}