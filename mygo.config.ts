// The configuration of the app, which `mygo dev` and `mygo build` evaluate with
// Bun, of the command running. The development app (`mygo dev`) opens links of a
// scheme of its own, for the installed app to keep mygo-music:// links.
export default ({ command }: { command: string }) => ({
  name: "MyGo Music",
  identifier: "dev.egoist.music",
  slug: "mygo-music",
  version: "0.1.26",
  out: "build",
  urlSchemes: [command === "dev" ? "mygo-music-dev" : "mygo-music"],
  updates: {
    publicKey: "WzJsOGNIuf6mcEqo5ff8jub+NoQQOEk4JXreLPYjgyQ=",
    github: "egoist/mygo-music",
  },
  macos: {
    icon: "icon/AppIcon.icon",
    minimumSystemVersion: "13.0",
    signingIdentity: "Developer ID Application: xinyu zeng (GJE9R5VE87)",
    notarize: { keychainProfile: "notary" },
  },
  linux: {
    comment: "A music player for your files and more",
    categories: ["AudioVideo", "Audio", "Player"],
    webview: false,
  },
  android: {
    minSdk: 26,
    // 读本地音乐库要的权限；INTERNET 与通知权限由 mygo 自动加。
    // READ_MEDIA_AUDIO 是 Android 13+ 的，旧系统仍靠 READ_EXTERNAL_STORAGE。
    permissions: [
      "READ_MEDIA_AUDIO",
      "READ_EXTERNAL_STORAGE",
      "FOREGROUND_SERVICE",
      "FOREGROUND_SERVICE_MEDIA_PLAYBACK",
      "WAKE_LOCK",
    ],
    // 发布版签名：keystore 与口令由 CI 的 MYGO_ANDROID_KEYSTORE_PASSWORD /
    // MYGO_ANDROID_KEY_PASSWORD 提供；没有就不给，构建自动退回 debug 签名。
    splash: "#102030",
  },
});
