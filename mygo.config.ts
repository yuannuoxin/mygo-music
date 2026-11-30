// The configuration of the app, which `mygo dev` and `mygo build` evaluate with
// Bun, of the command running. The development app (`mygo dev`) opens links of a
// scheme of its own, for the installed app to keep mygo-music:// links.
export default ({ command }: { command: string }) => ({
  name: "MyGo Music",
  identifier: "dev.egoist.music",
  slug: "mygo-music",
  version: "0.1.33",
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
      // 手机上没有可以读取整个音乐文件夹的“路径”：Android 的分区存储只给
      // 应用拷贝出来的文件。要像桌面版那样按目录扫描，就得让用户在系统设置里
      // 给本应用开「所有文件访问权限」。
      "MANAGE_EXTERNAL_STORAGE",
      "FOREGROUND_SERVICE",
      "FOREGROUND_SERVICE_MEDIA_PLAYBACK",
      "WAKE_LOCK",
    ],
    // 发布版签名：同一把 keystore 每次都签，升级安装才不会报“签名不一致”。
    // 口令由 CI 的 MYGO_ANDROID_KEYSTORE_PASSWORD / MYGO_ANDROID_KEY_PASSWORD 提供；
    // 本地没有这两个环境变量时构建退回 debug 签名（debug key 每次 CI 都是新的，
    // 所以本地/CI 的包不能互相覆盖安装）。
    keystore: "certs/android-upload.jks",
    keyAlias: "mygo",
    splash: "#102030",
  },
});







