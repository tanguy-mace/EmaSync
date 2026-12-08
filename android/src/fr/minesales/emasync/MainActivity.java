package fr.minesales.emasync;

import android.app.Activity;
import android.content.Context;
import android.content.Intent;
import android.graphics.Color;
import android.net.ConnectivityManager;
import android.net.LinkProperties;
import android.net.Network;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.util.Log;
import android.view.View;
import android.view.Window;
import android.view.WindowInsetsController;
import android.view.WindowManager;
import android.webkit.DownloadListener;
import android.webkit.JavascriptInterface;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.ProgressBar;

import java.io.BufferedReader;
import java.io.File;
import java.io.InputStreamReader;
import java.net.HttpURLConnection;
import java.net.InetAddress;
import java.net.URL;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

public class MainActivity extends Activity {
    private static final String TAG = "EmaSync";
    private static final int LOCAL_PORT = 18420;
    private static final String BASE_URL = "http://127.0.0.1:" + LOCAL_PORT;

    private static Process serverProcess;
    private WebView webView;
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private boolean pageLoaded = false;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        FrameLayout root = new FrameLayout(this);
        root.setFitsSystemWindows(true);
        root.setBackgroundColor(Color.parseColor("#F4F0EB"));

        webView = new WebView(this);
        webView.setBackgroundColor(Color.parseColor("#F4F0EB"));
        webView.setOverScrollMode(View.OVER_SCROLL_NEVER);
        configureWebView(webView);

        ProgressBar spinner = new ProgressBar(this);
        FrameLayout.LayoutParams spParams = new FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.WRAP_CONTENT,
                FrameLayout.LayoutParams.WRAP_CONTENT
        );
        spParams.gravity = android.view.Gravity.CENTER;

        root.addView(webView, new FrameLayout.LayoutParams(
                FrameLayout.LayoutParams.MATCH_PARENT,
                FrameLayout.LayoutParams.MATCH_PARENT
        ));
        root.addView(spinner, spParams);
        setContentView(root);
        applySystemBars("light");

        startEmbeddedServer();
        waitForServerAndLoad(spinner);
    }

    private void configureWebView(WebView wv) {
        WebSettings s = wv.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setDatabaseEnabled(true);
        s.setAllowFileAccess(false);
        s.setSupportMultipleWindows(false);
        s.setBuiltInZoomControls(false);
        s.setDisplayZoomControls(false);
        s.setUseWideViewPort(true);
        s.setLoadWithOverviewMode(true);
        s.setCacheMode(WebSettings.LOAD_DEFAULT);

        wv.addJavascriptInterface(new AndroidBridge(), "EmaSyncAndroid");
        wv.setWebChromeClient(new WebChromeClient());
        wv.setWebViewClient(new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                Uri uri = request.getUrl();
                if (uri == null) return false;
                String host = uri.getHost();
                if ("127.0.0.1".equals(host) || "localhost".equals(host)) {
                    return false;
                }
                openInBrowser(uri.toString());
                return true;
            }
        });

        wv.setDownloadListener(new DownloadListener() {
            @Override
            public void onDownloadStart(String url, String userAgent, String contentDisposition,
                                        String mimetype, long contentLength) {
                openInBrowser(url);
            }
        });
    }

    private synchronized void startEmbeddedServer() {
        if (serverProcess != null && isProcessAlive(serverProcess)) {
            return;
        }
        try {
            String nativeDir = getApplicationInfo().nativeLibraryDir;
            File bin = new File(nativeDir, "libemasync_server.so");
            if (!bin.exists()) {
                Log.e(TAG, "Embedded server binary missing at " + bin.getAbsolutePath());
                return;
            }

            ProcessBuilder pb = new ProcessBuilder(
                    bin.getAbsolutePath(),
                    "-host", "127.0.0.1",
                    "-port", String.valueOf(LOCAL_PORT)
            );
            Map<String, String> env = pb.environment();
            env.put("EMASYNC_DATA_DIR", getFilesDir().getAbsolutePath());
            env.put("EMASYNC_NO_BROWSER", "1");
            String dnsList = discoverSystemDns();
            if (!dnsList.isEmpty()) {
                env.put("EMASYNC_DNS", dnsList);
            }
            pb.redirectErrorStream(true);
            serverProcess = pb.start();

            final Process p = serverProcess;
            new Thread(() -> {
                try (BufferedReader br = new BufferedReader(new InputStreamReader(p.getInputStream()))) {
                    String line;
                    while ((line = br.readLine()) != null) {
                        Log.i(TAG, "[go] " + line);
                    }
                } catch (Exception ignored) {
                }
            }, "emasync-go-log").start();
        } catch (Exception e) {
            Log.e(TAG, "Failed to start embedded Go server", e);
        }
    }

    private boolean isProcessAlive(Process p) {
        try {
            p.exitValue();
            return false;
        } catch (IllegalThreadStateException e) {
            return true;
        }
    }

    private String discoverSystemDns() {
        try {
            ConnectivityManager cm = (ConnectivityManager) getSystemService(Context.CONNECTIVITY_SERVICE);
            if (cm == null) return "";
            Network active = cm.getActiveNetwork();
            if (active == null) return "";
            LinkProperties lp = cm.getLinkProperties(active);
            if (lp == null) return "";
            List<String> out = new ArrayList<>();
            for (InetAddress addr : lp.getDnsServers()) {
                String host = addr.getHostAddress();
                if (host != null && !host.isEmpty()) {
                    out.add(host);
                }
            }
            return String.join(",", out);
        } catch (Exception e) {
            return "";
        }
    }

    private void waitForServerAndLoad(final ProgressBar spinner) {
        new Thread(() -> {
            boolean ready = false;
            for (int i = 0; i < 80; i++) {
                try {
                    HttpURLConnection conn = (HttpURLConnection) new URL(BASE_URL + "/api/health").openConnection();
                    conn.setConnectTimeout(250);
                    conn.setReadTimeout(250);
                    int code = conn.getResponseCode();
                    conn.disconnect();
                    if (code == 200) {
                        ready = true;
                        break;
                    }
                } catch (Exception ignored) {
                }
                try {
                    Thread.sleep(50);
                } catch (InterruptedException ignored) {
                    break;
                }
            }
            final boolean ok = ready;
            mainHandler.post(() -> {
                spinner.setVisibility(View.GONE);
                if (ok && !pageLoaded) {
                    pageLoaded = true;
                    webView.loadUrl(BASE_URL);
                } else if (!ok) {
                    webView.loadDataWithBaseURL(
                            null,
                            "<html><body style='font-family:sans-serif;background:#F4F0EB;color:#1A1D46;padding:32px;'>" +
                                    "<h2>EmaSync</h2><p>Impossible de démarrer le moteur local.</p></body></html>",
                            "text/html",
                            "UTF-8",
                            null
                    );
                }
            });
        }, "emasync-health-wait").start();
    }

    private void openInBrowser(String url) {
        try {
            Intent intent = new Intent(Intent.ACTION_VIEW, Uri.parse(url));
            intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(intent);
        } catch (Exception e) {
            Log.e(TAG, "Failed to open URL: " + url, e);
        }
    }

    private void applySystemBars(String theme) {
        boolean isDark = "dark".equals(theme);
        int bg = Color.parseColor(isDark ? "#0E1027" : "#F4F0EB");

        Window w = getWindow();
        w.addFlags(WindowManager.LayoutParams.FLAG_DRAWS_SYSTEM_BAR_BACKGROUNDS);
        w.setStatusBarColor(bg);
        w.setNavigationBarColor(bg);

        if (webView != null) {
            webView.setBackgroundColor(bg);
            View parent = (View) webView.getParent();
            if (parent != null) {
                parent.setBackgroundColor(bg);
            }
        }

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            if (w.peekDecorView() != null) {
                WindowInsetsController ctrl = w.getInsetsController();
                if (ctrl != null) {
                    int mask = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS
                            | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                    ctrl.setSystemBarsAppearance(isDark ? 0 : mask, mask);
                }
            }
        } else {
            View decor = w.getDecorView();
            int flags = decor.getSystemUiVisibility();
            if (isDark) {
                flags &= ~View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
            } else {
                flags |= View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR;
            }
            decor.setSystemUiVisibility(flags);
        }
    }

    @Override
    public void onBackPressed() {
        if (webView != null) {
            webView.evaluateJavascript(
                    "(function(){ return window.__emasyncHandleBack ? window.__emasyncHandleBack() : false; })()",
                    value -> {
                        if (!"true".equals(value)) {
                            if (webView.canGoBack()) {
                                webView.goBack();
                            } else {
                                moveTaskToBack(true);
                            }
                        }
                    }
            );
            return;
        }
        super.onBackPressed();
    }

    private class AndroidBridge {
        @JavascriptInterface
        public void openExternalUrl(final String url) {
            mainHandler.post(() -> openInBrowser(url));
        }

        @JavascriptInterface
        public void setTheme(final String theme) {
            mainHandler.post(() -> applySystemBars(theme));
        }

        @JavascriptInterface
        public boolean isAndroidApp() {
            return true;
        }
    }
}
