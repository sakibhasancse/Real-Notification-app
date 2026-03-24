# NotifySaaS Demo App

This is a standalone application designed to test the end-user notification experience. It connects to the NotifySaaS notification system and displays real-time events.

## Features
- **Real-time Notifications**: Subscribes to the WebSocket gateway to receive live updates.
- **In-App Inbox**: Fetches a history of messages for a specific user.
- **Custom User ID**: Allows testing with different user IDs defined in the system.
- **Browser Notifications**: Supports native OS-level alerts.

## Getting Started

1.  Navigate to the `demo-app` directory:
    ```bash
    cd demo-app
    ```

2.  Install dependencies:
    ```bash
    npm install
    ```

3.  Run the development server:
    ```bash
    npm run dev
    ```

4.  Open the app in your browser (usually at [http://localhost:5174](http://localhost:5174)).

## Testing the Flow
1.  In the Demo App, note the **Target User ID** (default is the seeded test user).
2.  Go to the **NotifySaaS Admin Dashboard**.
3.  Navigate to **Send Test**.
4.  Enter the same User ID as in the Demo App.
5.  Send a message.
6.  The message should appear instantly in the Demo App's **Live Event Monitor**.
