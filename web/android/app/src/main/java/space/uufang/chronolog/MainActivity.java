package space.uufang.chronolog;

import android.Manifest;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.text.TextUtils;
import android.util.Log;
import android.view.Window;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebView;
import androidx.annotation.NonNull;
import androidx.core.app.ActivityCompat;
import androidx.core.app.NotificationCompat;
import androidx.core.app.NotificationManagerCompat;
import androidx.core.content.ContextCompat;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsControllerCompat;
import com.getcapacitor.Bridge;
import com.getcapacitor.BridgeActivity;
import java.util.List;
import org.json.JSONObject;

public class MainActivity extends BridgeActivity {

    private static final String TAG = "ChronoLogMainActivity";
    private static final String REMINDER_CHANNEL_ID = "chronolog_reminders";
    private static final String EXTRA_NOTE_ID = "chronolog_note_id";
    private static final int REQ_POST_NOTIFICATIONS = 1001;

    private final Object deepLinkLock = new Object();
    private String pendingDeepLinkNoteId = null;

    private Boolean lastStatusBarDark = null;
    private String lastStatusBarColorHex = null;

    private final Object notifyLock = new Object();
    private String pendingNotifyTitle = null;
    private String pendingNotifyBody = null;
    private String pendingNotifyNoteId = null;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        createNotificationChannel();
        registerNativeBridge();
        handleDeepLinkIntent(getIntent(), false);
    }

    @Override
    public void onResume() {
        super.onResume();
        if (lastStatusBarDark != null && lastStatusBarColorHex != null) {
            applyStatusBarTheme(lastStatusBarDark, lastStatusBarColorHex);
        }
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        if (intent != null) {
            setIntent(intent);
        }
        handleDeepLinkIntent(intent, true);
    }

    @Override
    public void onRequestPermissionsResult(
        int requestCode,
        @NonNull String[] permissions,
        @NonNull int[] grantResults
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == REQ_POST_NOTIFICATIONS) {
            boolean granted =
                grantResults.length > 0 && grantResults[0] == PackageManager.PERMISSION_GRANTED;
            String title;
            String body;
            String noteId;
            synchronized (notifyLock) {
                title = pendingNotifyTitle;
                body = pendingNotifyBody;
                noteId = pendingNotifyNoteId;
                pendingNotifyTitle = null;
                pendingNotifyBody = null;
                pendingNotifyNoteId = null;
            }
            if (granted && (title != null || body != null)) {
                postNativeNotificationInternal(title, body, noteId);
            }
        }
    }

    private void registerNativeBridge() {
        Bridge currentBridge = getBridge();
        if (currentBridge == null) {
            return;
        }
        WebView webView = currentBridge.getWebView();
        if (webView != null) {
            webView.addJavascriptInterface(new ChronoLogNativeBridge(), "ChronoLogNative");
        }
    }

    private void createNotificationChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationManager manager = getSystemService(NotificationManager.class);
            if (manager == null) {
                return;
            }
            NotificationChannel channel = new NotificationChannel(
                REMINDER_CHANNEL_ID,
                "ChronoLog 备忘提醒",
                NotificationManager.IMPORTANCE_HIGH
            );
            channel.setDescription("ChronoLog 笔记待办与本地深链提醒通知");
            channel.enableVibration(true);
            manager.createNotificationChannel(channel);
        }
    }

    private void handleDeepLinkIntent(Intent intent, boolean dispatchToWeb) {
        String noteId = extractNoteIdFromIntent(intent);
        if (TextUtils.isEmpty(noteId)) {
            return;
        }
        synchronized (deepLinkLock) {
            pendingDeepLinkNoteId = noteId;
        }
        if (dispatchToWeb) {
            dispatchDeepLinkToWeb(noteId);
        }
    }

    private String extractNoteIdFromIntent(Intent intent) {
        if (intent == null) {
            return "";
        }
        String extraId = intent.getStringExtra(EXTRA_NOTE_ID);
        if (!TextUtils.isEmpty(extraId)) {
            return sanitizeNoteId(extraId);
        }
        String fallbackExtraId = intent.getStringExtra("note_id");
        if (!TextUtils.isEmpty(fallbackExtraId)) {
            return sanitizeNoteId(fallbackExtraId);
        }

        Uri data = intent.getData();
        if (data == null) {
            return "";
        }

        String queryId = data.getQueryParameter("note_id");
        if (!TextUtils.isEmpty(queryId)) {
            return sanitizeNoteId(queryId);
        }
        String camelQueryId = data.getQueryParameter("noteId");
        if (!TextUtils.isEmpty(camelQueryId)) {
            return sanitizeNoteId(camelQueryId);
        }

        List<String> segments = data.getPathSegments();
        if (segments != null && !segments.isEmpty()) {
            if ("chronolog".equalsIgnoreCase(data.getScheme()) && "note".equalsIgnoreCase(data.getHost())) {
                return sanitizeNoteId(segments.get(0));
            }
            if (
                segments.size() >= 2 &&
                ("note".equalsIgnoreCase(segments.get(0)) || "notes".equalsIgnoreCase(segments.get(0)))
            ) {
                return sanitizeNoteId(segments.get(1));
            }
        }
        return "";
    }

    private String sanitizeNoteId(String raw) {
        if (raw == null) {
            return "";
        }
        String trimmed = raw.trim();
        if (trimmed.isEmpty() || trimmed.length() > 200) {
            return "";
        }
        return trimmed;
    }

    private void dispatchDeepLinkToWeb(String noteId) {
        Bridge currentBridge = getBridge();
        if (currentBridge == null || currentBridge.getWebView() == null) {
            return;
        }
        final WebView webView = currentBridge.getWebView();
        final String script =
            "window.dispatchEvent(new CustomEvent('chronolog:deeplink', { detail: { noteId: " +
            JSONObject.quote(noteId) +
            " } }));";
        runOnUiThread(() -> {
            try {
                webView.evaluateJavascript(script, null);
            } catch (Exception e) {
                Log.w(TAG, "evaluateJavascript deeplink dispatch failed", e);
            }
        });
    }

    private boolean isNotificationPermissionGranted() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            return (
                ContextCompat.checkSelfPermission(this, Manifest.permission.POST_NOTIFICATIONS) ==
                PackageManager.PERMISSION_GRANTED
            );
        }
        return NotificationManagerCompat.from(this).areNotificationsEnabled();
    }

    private void requestPostNotificationsPermission() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            runOnUiThread(() -> {
                try {
                    ActivityCompat.requestPermissions(
                        MainActivity.this,
                        new String[] { Manifest.permission.POST_NOTIFICATIONS },
                        REQ_POST_NOTIFICATIONS
                    );
                } catch (Exception e) {
                    Log.w(TAG, "requestPermissions failed", e);
                }
            });
        }
    }

    private boolean postNativeNotificationInternal(String title, String body, String noteId) {
        createNotificationChannel();
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !isNotificationPermissionGranted()) {
            return false;
        }

        String safeTitle = TextUtils.isEmpty(title) ? "ChronoLog 备忘提醒" : title.trim();
        String safeBody = TextUtils.isEmpty(body) ? "点击查看对应笔记详情" : body.trim();
        String safeNoteId = sanitizeNoteId(noteId);

        Intent intent = new Intent(this, MainActivity.class);
        intent.setAction("space.uufang.chronolog.OPEN_NOTE");
        intent.addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP | Intent.FLAG_ACTIVITY_CLEAR_TOP);
        if (!TextUtils.isEmpty(safeNoteId)) {
            intent.putExtra(EXTRA_NOTE_ID, safeNoteId);
            intent.setData(Uri.parse("chronolog://note?note_id=" + Uri.encode(safeNoteId)));
        }

        int requestCode = !TextUtils.isEmpty(safeNoteId)
            ? safeNoteId.hashCode()
            : (int) (System.currentTimeMillis() & 0x7fffffff);
        int flags = PendingIntent.FLAG_UPDATE_CURRENT;
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            flags |= PendingIntent.FLAG_IMMUTABLE;
        }

        PendingIntent pendingIntent = PendingIntent.getActivity(this, requestCode, intent, flags);

        NotificationCompat.Builder builder = new NotificationCompat.Builder(this, REMINDER_CHANNEL_ID)
            .setSmallIcon(R.mipmap.ic_launcher)
            .setContentTitle(safeTitle)
            .setContentText(safeBody)
            .setStyle(new NotificationCompat.BigTextStyle().bigText(safeBody))
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setCategory(NotificationCompat.CATEGORY_REMINDER)
            .setAutoCancel(true)
            .setContentIntent(pendingIntent);

        int notificationId = requestCode == 0 ? 10001 : requestCode;
        try {
            NotificationManagerCompat.from(this).notify(notificationId, builder.build());
            return true;
        } catch (SecurityException se) {
            Log.w(TAG, "Notification permission denied when posting notification", se);
            return false;
        } catch (Exception e) {
            Log.e(TAG, "Failed to post native notification", e);
            return false;
        }
    }

    @SuppressWarnings("deprecation")
    private void applyStatusBarTheme(boolean isDark, String colorHex) {
        final String fallbackHex = isDark ? "#070c17" : "#f2fbf7";
        final String targetHex = TextUtils.isEmpty(colorHex) ? fallbackHex : colorHex.trim();
        lastStatusBarDark = isDark;
        lastStatusBarColorHex = targetHex;

        runOnUiThread(() -> {
            Window window = getWindow();
            if (window == null) {
                return;
            }
            int parsedColor;
            try {
                parsedColor = Color.parseColor(targetHex);
            } catch (IllegalArgumentException ex) {
                parsedColor = Color.parseColor(fallbackHex);
            }

            try {
                window.getDecorView().setBackgroundColor(parsedColor);
                window.addFlags(WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS);
                window.clearFlags(WindowManager.LayoutParams.FLAG_TRANSLUCENT_STATUS);
                window.setStatusBarColor(parsedColor);
                window.setNavigationBarColor(parsedColor);

                WindowInsetsControllerCompat controller = WindowCompat.getInsetsController(
                    window,
                    window.getDecorView()
                );
                if (controller != null) {
                    controller.setAppearanceLightStatusBars(!isDark);
                    controller.setAppearanceLightNavigationBars(!isDark);
                }
            } catch (Exception e) {
                Log.w(TAG, "Failed to update status bar theme", e);
            }
        });
    }

    public class ChronoLogNativeBridge {

        @JavascriptInterface
        public void setStatusBarTheme(boolean isDark, String colorHex) {
            applyStatusBarTheme(isDark, colorHex);
        }

        @JavascriptInterface
        public boolean hasNotificationPermission() {
            return isNotificationPermissionGranted();
        }

        @JavascriptInterface
        public boolean requestNotificationPermission() {
            if (isNotificationPermissionGranted()) {
                return true;
            }
            requestPostNotificationsPermission();
            return false;
        }

        @JavascriptInterface
        public boolean showNativeNotification(String title, String body, String noteId) {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !isNotificationPermissionGranted()) {
                synchronized (notifyLock) {
                    pendingNotifyTitle = title;
                    pendingNotifyBody = body;
                    pendingNotifyNoteId = noteId;
                }
                requestPostNotificationsPermission();
                return false;
            }
            return postNativeNotificationInternal(title, body, noteId);
        }

        @JavascriptInterface
        public String consumePendingDeepLinkNoteId() {
            synchronized (deepLinkLock) {
                String current = pendingDeepLinkNoteId;
                pendingDeepLinkNoteId = null;
                return current != null ? current : "";
            }
        }
    }
}
