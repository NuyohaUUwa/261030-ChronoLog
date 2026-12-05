package space.uufang.chronolog;

import android.Manifest;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.ClipData;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageManager;
import android.graphics.Color;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.text.TextUtils;
import android.util.Base64;
import android.util.Log;
import android.view.Window;
import android.view.WindowManager;
import android.webkit.JavascriptInterface;
import android.webkit.WebView;
import androidx.activity.OnBackPressedCallback;
import androidx.annotation.NonNull;
import androidx.core.app.ActivityCompat;
import androidx.core.app.NotificationCompat;
import androidx.core.app.NotificationManagerCompat;
import androidx.core.content.ContextCompat;
import androidx.core.content.FileProvider;
import androidx.core.view.WindowCompat;
import androidx.core.view.WindowInsetsControllerCompat;
import com.getcapacitor.Bridge;
import com.getcapacitor.BridgeActivity;
import java.io.File;
import java.io.FileOutputStream;
import java.util.List;
import java.util.Locale;
import org.json.JSONObject;

public class MainActivity extends BridgeActivity {

    private static final String TAG = "ChronoLogMainActivity";
    private static final String REMINDER_CHANNEL_ID = "chronolog_reminders";
    private static final String EXTRA_NOTE_ID = "chronolog_note_id";
    private static final int REQ_POST_NOTIFICATIONS = 1001;
    private static final int MAX_SHARE_PNG_BYTES = 8 * 1024 * 1024;
    private static final String DATA_URL_PNG_PREFIX = "data:image/png;base64,";

    private OnBackPressedCallback backCallback;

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
        registerBackHandler();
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

    private void registerBackHandler() {
        backCallback = new OnBackPressedCallback(true) {
            @Override
            public void handleOnBackPressed() {
                Bridge currentBridge = getBridge();
                WebView webView = currentBridge != null ? currentBridge.getWebView() : null;
                if (webView == null) {
                    backCallback.setEnabled(false);
                    getOnBackPressedDispatcher().onBackPressed();
                    backCallback.setEnabled(true);
                    return;
                }
                try {
                    webView.evaluateJavascript(
                        "window.__chronologHandleBack ? window.__chronologHandleBack() : false",
                        value -> {
                            if (!"true".equals(value)) {
                                runOnUiThread(() -> {
                                    if (isFinishing() || isDestroyed()) {
                                        return;
                                    }
                                    backCallback.setEnabled(false);
                                    getOnBackPressedDispatcher().onBackPressed();
                                    backCallback.setEnabled(true);
                                });
                            }
                        }
                    );
                } catch (Exception e) {
                    Log.w(TAG, "evaluateJavascript back handler failed", e);
                    backCallback.setEnabled(false);
                    getOnBackPressedDispatcher().onBackPressed();
                    backCallback.setEnabled(true);
                }
            }
        };
        getOnBackPressedDispatcher().addCallback(this, backCallback);
    }

    @SuppressWarnings("deprecation")
    private PackageInfo getLegacyPackageInfo(PackageManager pm)
        throws PackageManager.NameNotFoundException {
        return pm.getPackageInfo(getPackageName(), 0);
    }

    private String sanitizeShareFileName(String rawFileName) {
        return sanitizeFileNameWithExt(rawFileName, ".png", "chronolog-card.png");
    }

    private String sanitizeFileNameWithExt(String rawFileName, String ext, String fallback) {
        String candidate = rawFileName == null ? "" : rawFileName.trim();
        candidate = candidate.replaceAll("[^a-zA-Z0-9._\\-\\u4e00-\\u9fa5]", "_");
        while (candidate.startsWith(".")) {
            candidate = candidate.substring(1);
        }
        candidate = candidate.replaceAll("\\.{2,}", ".");
        if (candidate.isEmpty() || ext.equalsIgnoreCase(candidate)) {
            return fallback;
        }
        if (!candidate.toLowerCase(Locale.ROOT).endsWith(ext)) {
            candidate = candidate + ext;
        }
        if (candidate.length() > 80) {
            candidate = candidate.substring(0, 80 - ext.length()) + ext;
        }
        return candidate;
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
            .setSmallIcon(R.drawable.ic_stat_chronolog)
            .setColor(0xFF059669)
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

        @JavascriptInterface
        public String getAppVersion() {
            try {
                PackageManager pm = getPackageManager();
                PackageInfo info;
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                    info = pm.getPackageInfo(
                        getPackageName(),
                        PackageManager.PackageInfoFlags.of(0)
                    );
                } else {
                    info = getLegacyPackageInfo(pm);
                }
                if (info != null && !TextUtils.isEmpty(info.versionName)) {
                    return info.versionName;
                }
            } catch (Exception e) {
                Log.w(TAG, "Failed to read package versionName", e);
            }
            return "1.2.0";
        }

        @JavascriptInterface
        public boolean sharePngDataUrl(String dataUrl, String fileName) {
            if (TextUtils.isEmpty(dataUrl)) {
                return false;
            }
            try {
                String payload = dataUrl.trim();
                if (payload.regionMatches(true, 0, DATA_URL_PNG_PREFIX, 0, DATA_URL_PNG_PREFIX.length())) {
                    payload = payload.substring(DATA_URL_PNG_PREFIX.length());
                }
                if (TextUtils.isEmpty(payload) || payload.length() > 12 * 1024 * 1024) {
                    return false;
                }

                byte[] bytes = Base64.decode(payload, Base64.DEFAULT);
                if (bytes == null || bytes.length == 0 || bytes.length > MAX_SHARE_PNG_BYTES) {
                    return false;
                }

                String safeName = sanitizeShareFileName(fileName);
                File sharedDir = new File(getCacheDir(), "shared");
                if (!sharedDir.isDirectory() && !sharedDir.mkdirs()) {
                    return false;
                }

                File outFile = new File(sharedDir, safeName);
                try (FileOutputStream fos = new FileOutputStream(outFile, false)) {
                    fos.write(bytes);
                    fos.flush();
                }

                Uri contentUri = FileProvider.getUriForFile(
                    MainActivity.this,
                    getPackageName() + ".fileprovider",
                    outFile
                );

                Intent shareIntent = new Intent(Intent.ACTION_SEND);
                shareIntent.setType("image/png");
                shareIntent.putExtra(Intent.EXTRA_STREAM, contentUri);
                shareIntent.setClipData(ClipData.newRawUri("ChronoLog Card", contentUri));
                shareIntent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);

                Intent chooser = Intent.createChooser(shareIntent, "分享或保存手账卡片");
                chooser.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);

                runOnUiThread(() -> {
                    if (isFinishing() || isDestroyed()) {
                        return;
                    }
                    try {
                        startActivity(chooser);
                    } catch (Exception e) {
                        Log.w(TAG, "Failed to start share chooser", e);
                    }
                });
                return true;
            } catch (Exception e) {
                Log.w(TAG, "sharePngDataUrl failed", e);
                return false;
            }
        }

        @JavascriptInterface
        public boolean shareMarkdownFile(String content, String fileName) {
            if (TextUtils.isEmpty(content)) {
                return false;
            }
            try {
                byte[] bytes = content.getBytes(java.nio.charset.StandardCharsets.UTF_8);
                if (bytes.length == 0 || bytes.length > 2 * 1024 * 1024) {
                    return false;
                }
                String safeName = sanitizeFileNameWithExt(fileName, ".md", "chronolog-review.md");
                File sharedDir = new File(getCacheDir(), "shared");
                if (!sharedDir.isDirectory() && !sharedDir.mkdirs()) {
                    return false;
                }
                File outFile = new File(sharedDir, safeName);
                try (FileOutputStream fos = new FileOutputStream(outFile, false)) {
                    fos.write(bytes);
                    fos.flush();
                }

                Uri contentUri = FileProvider.getUriForFile(
                    MainActivity.this,
                    getPackageName() + ".fileprovider",
                    outFile
                );

                Intent shareIntent = new Intent(Intent.ACTION_SEND);
                shareIntent.setType("text/markdown");
                shareIntent.putExtra(Intent.EXTRA_STREAM, contentUri);
                shareIntent.putExtra(Intent.EXTRA_SUBJECT, safeName);
                shareIntent.setClipData(ClipData.newRawUri("ChronoLog Review", contentUri));
                shareIntent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);

                Intent chooser = Intent.createChooser(shareIntent, "导出或分享复盘 Markdown");
                chooser.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);

                runOnUiThread(() -> {
                    if (isFinishing() || isDestroyed()) {
                        return;
                    }
                    try {
                        startActivity(chooser);
                    } catch (Exception e) {
                        Log.w(TAG, "Failed to start markdown share chooser", e);
                    }
                });
                return true;
            } catch (Exception e) {
                Log.w(TAG, "shareMarkdownFile failed", e);
                return false;
            }
        }
    }
}
