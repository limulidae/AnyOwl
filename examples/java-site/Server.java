// A small chat site, answered by the AI its visitors already have at home. Nothing but Java 21: java Server.java
//
// From the top: what to change for your own site, what the page needs, asking a question, the door where an ai-porter
// calls (/porter), and at the end the plain HTTP and JSON that a framework would do for you.

import java.io.*;
import java.math.BigDecimal;
import java.net.*;
import java.nio.file.*;
import java.security.*;
import java.util.*;
import java.util.concurrent.*;
import java.util.concurrent.locks.ReentrantLock;
import java.util.stream.Stream;

import static java.nio.charset.StandardCharsets.UTF_8;
import static java.util.stream.Collectors.joining;

public class Server {
    static final int PORT = Integer.parseInt(System.getenv().getOrDefault("PORT", "7792"));

    // For your own site: its public address (wss://your.site/porter), its name, and who the AI is there.
    static final String DOOR = "ws://127.0.0.1:" + PORT + "/porter";
    static final String NAME = "Small talk", ABOUT = "A small chat";
    static final String SYSTEM = "You are good company in a small chat. Answer briefly, in the language you are spoken to.";

    // For your own site: whoever is signed in. Here everyone is one person.
    static String me(Request request) { return "me@example.com"; }

    // For your own site: a table in your database. Here it is a file with a line for each linked computer: the SHA-256 of
    // its token, and the account. The token itself is never written down.
    static final Path TOKENS = Path.of("tokens.txt");
    static final Map<String, Computer> computers = new ConcurrentHashMap<>();

    static synchronized void save() throws IOException {
        Files.write(TOKENS, computers.entrySet().stream().map(e -> e.getKey() + " " + e.getValue().account).toList());
    }

    /** A linked computer. It stays when its line breaks: another line soon takes the place of that one. */
    static class Computer {
        final String account;
        volatile Line line;
        volatile long lastHere = System.currentTimeMillis();

        Computer(String account) { this.account = account; }

        boolean connected() { return line != null && line.open() && line.status != null; }

        /** Laptops sleep and lines break: only after 75 seconds is it called off. */
        boolean mayComeBack() { return System.currentTimeMillis() - lastHere < 75_000; }
    }

    /** A question on its way. What its computer tells about it, and the wish to stop it, arrive in the inbox. */
    static class Question {
        final BlockingQueue<Map<String, Object>> inbox = new LinkedBlockingQueue<>();
        volatile Computer computer;
    }

    record Code(String account, long until) {}

    static final Map<String, Object> STOP = Map.of();
    static final Map<String, Code> codes = new ConcurrentHashMap<>();
    static final Map<String, Question> questions = new ConcurrentHashMap<>(); // By account and id: nobody meets another's.
    static final SecureRandom random = new SecureRandom();

    public static void main(String[] args) throws IOException {
        if (Files.exists(TOKENS)) for (String line : Files.readAllLines(TOKENS)) {
            String[] part = line.split(" ", 2);
            computers.put(part[0], new Computer(part[1]));
        }
        try (var server = new ServerSocket(PORT, 50, InetAddress.getByName("127.0.0.1"))) {
            System.out.println("Small talk is at http://127.0.0.1:" + PORT);
            while (true) {
                Socket socket = server.accept();
                Thread.startVirtualThread(() -> serve(socket));
            }
        }
    }

    // ---- What the page needs

    static void serve(Socket socket) {
        try (socket) {
            socket.setSoTimeout(10_000);
            var in = new DataInputStream(new BufferedInputStream(socket.getInputStream()));
            var out = socket.getOutputStream();
            Request request = Request.read(in);
            String account = me(request), from = request.headers.getOrDefault("sec-fetch-site", "none");
            if (request.method.equals("POST") && !Set.of("same-origin", "none").contains(from)) {
                reply(out, "403 Forbidden", "text/plain", "Other sites may not ask in your name.");
                return;
            }
            switch (request.method + " " + request.path) {
                case "GET /" -> page(out, "index.html", "text/html");
                case "GET /chat.css" -> page(out, "chat.css", "text/css");
                case "GET /chat.js" -> page(out, "chat.js", "text/javascript");
                case "GET /porter" -> new Line(socket, in, out).run(request.headers.get("sec-websocket-key"));
                case "GET /api/me" -> {
                    Computer computer = newest(account);
                    reply(out, "200 OK", "application/json", Json.write(object("linked", computersOf(account).findAny().isPresent(),
                        "status", computer == null ? null : computer.line.status)));
                }
                case "POST /api/link" -> {
                    String code = newCode(account);
                    String open = "ai-porter://link?site=" + URLEncoder.encode(DOOR, UTF_8) + "&code=" + code;
                    reply(out, "200 OK", "application/json", Json.write(object("code", code, "site", DOOR, "open", open)));
                }
                case "POST /api/ask" -> ask(account, Json.read(request.body), socket);
                case "POST /api/stop" -> {
                    Question question = questions.get(account + " " + text(Json.read(request.body), "id"));
                    if (question != null) question.inbox.add(STOP);
                    reply(out, "204 No Content", "text/plain", "");
                }
                default -> reply(out, "404 Not Found", "text/plain", "There is nothing here.");
            }
        } catch (IOException | InterruptedException e) {
            // Whoever called has gone, or did not speak the language. Their line is closed, and that is all.
        }
    }

    static void page(OutputStream out, String file, String type) throws IOException {
        reply(out, "200 OK", type + "; charset=utf-8", Files.readString(Path.of("../chat-site/public", file)));
    }

    static Stream<Computer> computersOf(String account) {
        return computers.values().stream().filter(c -> c.account.equals(account));
    }

    /** The computer to ask: of those connected the last to come, but one that is ready before one that is not. */
    static Computer newest(String account) {
        return computersOf(account).filter(Computer::connected)
            .max(Comparator.comparing((Computer c) -> c.line.status.get("ready") == Boolean.TRUE).thenComparing(c -> c.lastHere))
            .orElse(null);
    }

    /** Good once, for ten minutes. */
    static String newCode(String account) {
        long now = System.currentTimeMillis();
        codes.values().removeIf(c -> c.until < now);
        String code = random.ints(8, 0, 31).mapToObj(i -> "ABCDEFGHJKMNPQRSTUVWXYZ23456789".substring(i, i + 1)).collect(joining());
        codes.put(code, new Code(account, now + 600_000));
        return code;
    }

    // ---- Asking

    /** Asks, and passes on what happens as it happens, over as many lines as it takes. */
    static void ask(String account, Map<String, Object> body, Socket browser) throws IOException, InterruptedException {
        String id = text(body, "id"), key = account + " " + id;
        // `remember` keeps the talk going: the answer brings a `conversation`, and the page sends it back as `after`.
        var ask = object("type", "ask", "id", id, "text", text(body, "text"), "system", SYSTEM, "remember", true,
            "after", text(body, "after"), "lang", text(body, "lang"));
        var stop = object("type", "stop", "id", id);
        var question = new Question();
        if (id.isEmpty() || questions.putIfAbsent(key, question) != null) {
            reply(browser.getOutputStream(), "400 Bad Request", "text/plain", "Every question needs an id of its own.");
            return;
        }
        browser.setSoTimeout(0);
        Thread.startVirtualThread(() -> { // The browser says nothing more: this ends when it goes away, and nobody needs the answer.
            try {
                browser.getInputStream().transferTo(OutputStream.nullOutputStream());
            } catch (IOException e) { /* Gone as well. */ }
            question.inbox.add(STOP);
        });
        try {
            reply(browser.getOutputStream(), "200 OK", "application/x-ndjson; charset=utf-8", "");
            boolean stopping = false;
            int seen = 0;
            for (Line line = null; ; ) {
                if (line == null || !line.open()) {
                    // A question stays with the computer it was given to: that one may have the answer already.
                    Computer computer = question.computer != null ? question.computer : newest(account);
                    if (computer != null && computer.connected()) {
                        question.computer = computer;
                        line = computer.line;
                        if (seen > 0) ask.put("seen", seen);
                        line.say(ask);
                        if (stopping) line.say(stop);
                    } else if (computer != null ? !computer.mayComeBack() : computersOf(account).noneMatch(Computer::mayComeBack)) {
                        tell(browser, trouble(ask, "computer_off"));
                        return;
                    }
                }
                Map<String, Object> event = question.inbox.poll(200, TimeUnit.MILLISECONDS);
                if (event == STOP && !stopping) {
                    stopping = true;
                    if (line != null && line.open()) line.say(stop); // The last event then says that it was stopped.
                    else {
                        tell(browser, trouble(ask, "stopped"));
                        browser.close();
                        if (line == null) return; // Else its computer is still at work on it, and hears of it when it is back.
                    }
                } else if (event != null && event != STOP) {
                    boolean last = Set.of("done", "error").contains(text(event, "type"));
                    int n = event.get("n") instanceof Number number ? number.intValue() : 0;
                    if (n <= seen && !last) continue; // It came twice, before and after a broken line.
                    seen = n;
                    tell(browser, event);
                    if (last) return;
                }
            }
        } finally {
            questions.remove(key);
        }
    }

    static void tell(Socket browser, Map<String, Object> event) {
        try {
            browser.getOutputStream().write((Json.write(event) + "\n").getBytes(UTF_8));
        } catch (IOException e) {
            // It went away. The question is stopped then, and its end is waited for.
        }
    }

    /** What the site has to say itself, when no computer can: what happened and what to do, in English and in Chinese. */
    static final Map<String, List<String>> TROUBLES = Map.of(
        "computer_off", List.of("Your computer is not connected.", "See that it is on and runs ai-porter, then ask again.",
            "你的電腦沒有連線。", "看看電腦有沒有開、ai-porter 有沒有在執行，再問一次。"),
        "stopped", List.of("The question was stopped.", "", "這個問題被停掉了。", ""));

    static Map<String, Object> trouble(Map<String, Object> ask, String code) {
        int from = ask.get("lang").equals("zh-TW") ? 2 : 0;
        return object("type", "error", "id", ask.get("id"), "code", code,
            "message", TROUBLES.get(code).get(from), "fix", TROUBLES.get(code).get(from + 1));
    }

    // ---- The door: the ai-porter on somebody's computer calls here, over a WebSocket

    static class Line {
        final Socket socket;
        final DataInputStream in;
        final OutputStream out;
        final ReentrantLock writing = new ReentrantLock();
        volatile Map<String, Object> status; // Which AIs it has, and whether they are ready. Null until it has said so.

        Line(Socket socket, DataInputStream in, OutputStream out) { this.socket = socket; this.in = in; this.out = out; }

        boolean open() { return !socket.isClosed(); }

        void run(String key) throws IOException {
            if (key == null) {
                reply(out, "426 Upgrade Required", "text/plain", "This is the door for ai-porter.");
                return;
            }
            String accept = Base64.getEncoder().encodeToString(hash("SHA-1", key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"));
            out.write(("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
                + "Sec-WebSocket-Accept: " + accept + "\r\n\r\n").getBytes(UTF_8));
            Map<String, Object> hello = hear();
            socket.setSoTimeout(70_000); // It pings every 25 seconds. Silence for this long is a broken line.
            if (!text(hello, "type").equals("hello")) return;
            if (hello.containsKey("code")) link(text(hello, "code").toUpperCase()); else welcome(sha256(text(hello, "token")));
            send(8, new byte[0]);
        }

        /** The first time, with the code that the page showed. */
        void link(String shown) throws IOException {
            Code code = codes.remove(shown);
            if (code == null || code.until < System.currentTimeMillis()) {
                say(object("type", "refused"));
                return;
            }
            say(object("type", "who", "app", NAME, "about", ABOUT, "account", code.account));
            while (!text(hear(), "type").equals("agree")) continue; // Whoever says no just hangs up.
            byte[] secret = new byte[32];
            random.nextBytes(secret);
            String token = HexFormat.of().formatHex(secret);
            computers.put(sha256(token), new Computer(code.account));
            save();
            say(object("type", "linked", "token", token)); // With it, the computer calls again.
        }

        /** Every time after that. */
        void welcome(String token) throws IOException {
            Computer computer = computers.get(token);
            if (computer == null) {
                say(object("type", "refused"));
                return;
            }
            Line before = computer.line;
            computer.line = this;
            computer.lastHere = System.currentTimeMillis();
            if (before != null) before.socket.close();
            say(object("type", "welcome"));
            try {
                while (true) {
                    Map<String, Object> message = hear();
                    if (text(message, "type").equals("status")) status = message;
                    if (text(message, "type").equals("bye")) {
                        computers.remove(token);
                        save();
                        return;
                    }
                    // What has an id is about a question. Only the computer that was asked is listened to.
                    Question question = questions.get(computer.account + " " + text(message, "id"));
                    if (question != null && question.computer == computer) question.inbox.add(message);
                }
            } finally {
                computer.lastHere = computers.containsKey(token) ? System.currentTimeMillis() : 0; // Once unlinked, it never comes back.
                socket.close();
            }
        }

        void say(Map<String, Object> message) {
            try {
                send(1, Json.write(message).getBytes(UTF_8));
            } catch (IOException e) {
                // The line is broken. hear() finds that out too, and the questions go on over the next one.
            }
        }

        /** Sends a WebSocket frame: 1 is text, 8 goodbye, 10 the answer to a ping. */
        void send(int kind, byte[] data) throws IOException {
            var bytes = new ByteArrayOutputStream();
            var frame = new DataOutputStream(bytes);
            frame.write(128 | kind);
            frame.write(data.length < 126 ? data.length : data.length < 65536 ? 126 : 127);
            if (data.length >= 65536) frame.writeLong(data.length); else if (data.length >= 126) frame.writeShort(data.length);
            frame.write(data);
            writing.lock();
            try { bytes.writeTo(out); } finally { writing.unlock(); }
        }

        /** Waits for the next message, which may come in several frames, and answers pings meanwhile. */
        Map<String, Object> hear() throws IOException {
            for (var message = new ByteArrayOutputStream(); ; ) {
                int first = in.readUnsignedByte(), second = in.readUnsignedByte(), kind = first & 15, size = second & 127;
                long length = size == 126 ? in.readUnsignedShort() : size == 127 ? in.readLong() : size;
                if (second < 128 || length < 0 || message.size() + length > 32 << 20) throw new IOException("Not a porter");
                byte[] mask = in.readNBytes(4), data = in.readNBytes((int) length);
                if (data.length < length) throw new EOFException();
                for (int i = 0; i < data.length; i++) data[i] ^= mask[i % 4];
                if (kind == 8) {
                    send(8, data);
                    throw new EOFException();
                }
                if (kind == 9) send(10, data);
                if (kind < 2) message.write(data);
                if (kind < 2 && first >= 128) return Json.read(message.toByteArray());
            }
        }
    }

    static byte[] hash(String how, String text) {
        try {
            return MessageDigest.getInstance(how).digest(text.getBytes(UTF_8));
        } catch (NoSuchAlgorithmException e) {
            throw new IllegalStateException(e);
        }
    }

    static String sha256(String token) { return HexFormat.of().formatHex(hash("SHA-256", token)); }

    // ---- What a framework would do for you: HTTP

    record Request(String method, String path, Map<String, String> headers, byte[] body) {
        static Request read(InputStream in) throws IOException {
            String[] first = line(in).split("[ ?]");
            var headers = new HashMap<String, String>();
            for (String line; !(line = line(in)).isEmpty(); ) {
                String[] part = line.split(":", 2);
                if (part.length < 2 || headers.size() > 100) throw new IOException("Not HTTP");
                headers.put(part[0].toLowerCase(), part[1].strip());
            }
            String length = headers.getOrDefault("content-length", "0");
            if (first.length < 3 || !length.matches("\\d{1,6}")) throw new IOException("Not HTTP, or too long");
            return new Request(first[0], first[1], headers, in.readNBytes(Integer.parseInt(length)));
        }

        static String line(InputStream in) throws IOException {
            var line = new ByteArrayOutputStream();
            for (int b; (b = in.read()) != '\n'; line.write(b)) if (b < 0 || line.size() > 8000) throw new IOException("Not HTTP");
            return line.toString(UTF_8).strip();
        }
    }

    static void reply(OutputStream out, String status, String type, String body) throws IOException {
        out.write(("HTTP/1.1 " + status + "\r\nContent-Type: " + type + "\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n"
            + body).getBytes(UTF_8));
    }

    // ---- And JSON: objects are maps, arrays are lists, numbers are BigDecimal. In a site of your own, use the library you have.

    /** An object, from names and values in turn. */
    static Map<String, Object> object(Object... pairs) {
        var map = new LinkedHashMap<String, Object>();
        for (int i = 0; i < pairs.length; i += 2) map.put((String) pairs[i], pairs[i + 1]);
        return map;
    }

    /** The text by this name, or "" when there is none. */
    static String text(Map<String, Object> map, String name) { return map.get(name) instanceof String text ? text : ""; }

    static class Json {
        final String s;
        int at;

        Json(String s) { this.s = s; }

        @SuppressWarnings("unchecked")
        static Map<String, Object> read(byte[] bytes) throws IOException {
            try {
                return (Map<String, Object>) new Json(new String(bytes, UTF_8)).value();
            } catch (RuntimeException | StackOverflowError e) {
                throw new IOException("Not a JSON object", e);
            }
        }

        Object value() {
            if (next('"')) return string();
            if (next('{')) {
                var map = new LinkedHashMap<String, Object>();
                while (!next('}')) {
                    if (!map.isEmpty()) need(',');
                    need('"');
                    String name = string();
                    need(':');
                    map.put(name, value());
                }
                return map;
            }
            if (next('[')) {
                var list = new ArrayList<Object>();
                while (!next(']')) {
                    if (!list.isEmpty()) need(',');
                    list.add(value());
                }
                return list;
            }
            int from = at;
            while (at < s.length() && ",]} \t\r\n".indexOf(s.charAt(at)) < 0) at++;
            String word = s.substring(from, at);
            return switch (word) {
                case "true", "false" -> word.equals("true");
                case "null" -> null;
                default -> new BigDecimal(word);
            };
        }

        /** Goes past this character, if it is the next one that is no space. */
        boolean next(char wanted) {
            while (" \t\r\n".indexOf(s.charAt(at)) >= 0) at++;
            if (s.charAt(at) != wanted) return false;
            at++;
            return true;
        }

        void need(char wanted) { if (!next(wanted)) throw new IllegalArgumentException(wanted + " is missing"); }

        String string() {
            var text = new StringBuilder();
            for (char c; (c = s.charAt(at++)) != '"'; text.append(c)) if (c == '\\') {
                c = s.charAt(at++);
                int control = "bfnrt".indexOf(c);
                if (control >= 0) c = "\b\f\n\r\t".charAt(control);
                if (c == 'u') c = (char) Integer.parseInt(s.substring(at, at += 4), 16);
            }
            return text.toString();
        }

        static String write(Object value) {
            if (value instanceof Map<?, ?> map) return map.entrySet().stream()
                .map(e -> write(e.getKey()) + ":" + write(e.getValue())).collect(joining(",", "{", "}"));
            if (value instanceof List<?> list) return list.stream().map(Json::write).collect(joining(",", "[", "]"));
            if (!(value instanceof String text)) return String.valueOf(value);
            return text.chars().mapToObj(c -> c == '"' || c == '\\' ? "\\" + (char) c : c < ' ' ? String.format("\\u%04x", c)
                : String.valueOf((char) c)).collect(joining("", "\"", "\""));
        }
    }
}
