// A small chat site without an AI of its own: the ai-porter on each person's computer answers with theirs.
// Run it with `dotnet run` and open http://127.0.0.1:7793. For a site of your own, change what is marked YOURS.
using System.Net.WebSockets;
using System.Security.Cryptography;
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;
using System.Text.Json.Serialization;
using System.Threading.Channels;
using Microsoft.Extensions.FileProviders;

var builder = WebApplication.CreateBuilder(args);
builder.WebHost.UseUrls("http://127.0.0.1:" + (Environment.GetEnvironmentVariable("PORT") ?? "7793"));
builder.Logging.SetMinimumLevel(LogLevel.Warning);
builder.Services.Configure<HostOptions>(o => o.ShutdownTimeout = TimeSpan.FromSeconds(1)); // Open lines would hold up a restart.
var app = builder.Build();
var folder = app.Environment.ContentRootPath; // Where this file is.

// YOURS: the account of whoever is signed in. Here everyone is one person.
string Me(HttpContext http) => "me@example.com";

// YOURS: a table in your database. Only the SHA-256 of each token is kept, with the account it belongs to.
var file = Path.Combine(folder, "tokens.json");
var tokens = File.Exists(file) ? JsonSerializer.Deserialize<Dictionary<string, string>>(File.ReadAllText(file))! : [];
var computers = tokens.ToDictionary(t => t.Key, t => new Computer(t.Key, t.Value));
void Save() => File.WriteAllText(file, JsonSerializer.Serialize(computers.ToDictionary(c => c.Key, c => c.Value.Account)));
string Hash(string token) => Convert.ToHexString(SHA256.HashData(Encoding.UTF8.GetBytes(token)));

var codes = new Dictionary<string, (string Account, DateTime Until)>();
var questions = new Dictionary<string, Question>(); // Those without an answer yet, by id.
var door = new object(); // Locked by whoever reads or changes any of these.

// ---- What the page asks for

app.Use(async (http, next) =>
{
    if (http.Request.Method == "POST") http.Request.ContentType = "application/json"; // Whatever the sender calls it.
    // A page of another site must not ask in this person's name.
    var from = http.Request.Headers["Sec-Fetch-Site"].ToString();
    if (http.Request.Method == "POST" && from is not ("" or "same-origin")) http.Response.StatusCode = 403;
    else await next();
});
app.UseRouting(); // Here and not earlier, so that it sees the content type set above.
app.UseFileServer(new FileServerOptions { FileProvider = new PhysicalFileProvider(Path.GetFullPath("../chat-site/public", folder)) });
app.UseWebSockets();

app.MapGet("/api/me", (HttpContext http) =>
{
    lock (door) return Results.Json(new { linked = computers.Values.Any(c => c.Account == Me(http)), status = Best(Me(http))?.Status?.DeepClone() });
});

app.MapPost("/api/link", (HttpContext http) =>
{
    var code = RandomNumberGenerator.GetString("ABCDEFGHJKMNPQRSTUVWXYZ23456789", 8);
    lock (door)
    {
        foreach (var old in codes.Where(c => c.Value.Until < DateTime.UtcNow)) codes.Remove(old.Key);
        codes[code] = (Me(http), DateTime.UtcNow.AddMinutes(10));
    }
    // YOURS: behind a proxy, write your public address here, as https://your.site/porter
    var site = $"{http.Request.Scheme}://{http.Request.Host}/porter";
    return Results.Json(new { code, site, open = $"ai-porter://link?site={Uri.EscapeDataString(site)}&code={code}" });
});

app.MapPost("/api/ask", async (Ask ask, HttpContext http) =>
{
    if (string.IsNullOrEmpty(ask.Id) || string.IsNullOrEmpty(ask.Text)) return Results.BadRequest();
    var question = new Question(Me(http), ask with { After = ask.After == "" ? null : ask.After });
    lock (door) if (!questions.TryAdd(ask.Id, question)) return Results.Conflict();
    using var watch = new Timer(_ => GiveUp(question), null, 0, 1000);
    http.Response.ContentType = "application/x-ndjson";
    var answered = false;
    Give(question.Account);
    try
    {
        await foreach (var e in question.Events.Reader.ReadAllAsync(http.RequestAborted))
        {
            answered = (string?)e["type"] is "done" or "error";
            await http.Response.WriteAsync(e.ToJsonString() + "\n");
            await http.Response.Body.FlushAsync();
        }
    }
    catch (OperationCanceledException) { } // Whoever asked has gone.
    if (!answered) Stop(question);
    lock (door) questions.Remove(ask.Id);
    return Results.Empty;
});

app.MapPost("/api/stop", (Ask ask, HttpContext http) =>
{
    lock (door) if (questions.TryGetValue(ask.Id ?? "", out var question) && question.Account == Me(http)) Stop(question);
    return Results.NoContent();
});

// ---- The door for the computers

app.Map("/porter", async (HttpContext http) =>
{
    if (!http.WebSockets.IsWebSocketRequest) { http.Response.StatusCode = 400; return; }
    using var socket = await http.WebSockets.AcceptWebSocketAsync();
    var line = new Line(socket);
    if (await Meet(line) is not { } computer) return;
    try { await Listen(computer, line); }
    finally
    {
        lock (door) if (computer.Line == line) (computer.Line, computer.Status, computer.Since) = (null, null, DateTime.UtcNow);
        Give(computer.Account); // Another of their computers may take what this one had not begun.
    }
});

app.Run();

// Who is calling? A code links a new computer, a token is from one we know. Anyone else is sent away.
async Task<Computer?> Meet(Line line)
{
    var hello = await line.Hear(TimeSpan.FromSeconds(10));
    if ((string?)hello?["type"] != "hello") return null;
    Computer? computer = null;
    if ((string?)hello["code"] is { } code)
    {
        (string Account, DateTime Until) link;
        lock (door) codes.Remove(code, out link);
        if (link.Until > DateTime.UtcNow)
        {
            // YOURS: the name of your site, and what it wants the AI for.
            await line.Say(new { type = "who", app = "Small talk", account = link.Account, about = "A small chat" });
            if ((string?)(await line.Hear(TimeSpan.FromMinutes(10)))?["type"] != "agree") return null;
            var token = Convert.ToHexString(RandomNumberGenerator.GetBytes(32));
            computer = new Computer(Hash(token), link.Account);
            lock (door) { computers[computer.Hash] = computer; Save(); }
            await line.Say(new { type = "linked", token });
        }
    }
    else if ((string?)hello["token"] is { } token)
    {
        lock (door) computers.TryGetValue(Hash(token), out computer);
        if (computer != null)
        {
            line.Most = 32 * 1024 * 1024;
            await line.Say(new { type = "welcome" });
        }
    }
    if (computer == null) await line.Say(new { type = "refused" });
    else lock (door) (computer.Line, computer.Status, computer.Since) = (line, null, DateTime.UtcNow);
    return computer;
}

async Task Listen(Computer computer, Line line)
{
    // ASP.NET answers the porter's pings without telling us, so ask for a sign of life ourselves.
    using var ping = new Timer(_ => _ = line.Say(new { type = "ping" }), null, 25_000, 25_000);
    while (await line.Hear(TimeSpan.FromSeconds(70)) is { } m)
    {
        if (computer.Line != line) return; // It has called again since.
        var type = (string?)m["type"];
        if (type == "status")
        {
            lock (door)
            {
                computer.Status = m;
                foreach (var id in computer.Stops) _ = line.Say(new { type = "stop", id });
                computer.Stops.Clear();
            }
            Give(computer.Account);
        }
        else if (type == "bye") // The person has unlinked us.
        {
            lock (door) { computers.Remove(computer.Hash); Save(); }
            return;
        }
        // An event counts once, and only from the computer that was asked. Kinds we don't know are passed on like the rest.
        else lock (door)
            if ((string?)m["id"] is { } id && questions.TryGetValue(id, out var q) && q.Line == line && (int?)m["n"] > q.Seen)
            {
                q.Seen = (int)m["n"]!;
                q.Tell(m);
            }
    }
}

// The computer that connected last, before all one that is ready.
Computer? Best(string account) => computers.Values.Where(c => c.Account == account && c.Status != null)
    .OrderByDescending(c => (bool?)c.Status!["ready"]).ThenByDescending(c => c.Since).FirstOrDefault();

// Asks this account's questions that are not on a working line: new ones, and those whose line broke.
void Give(string account)
{
    lock (door) foreach (var q in questions.Values.Where(q => q.Account == account && !q.OnLine))
    {
        var computer = q.Seen > 0 ? q.Computer : Best(account); // Once one has begun to answer, it stays with that one.
        if (computer?.Status == null) continue;
        if (computer != q.Computer) q.Computer?.Stops.Add(q.Ask.Id);
        (q.Computer, q.Line) = (computer, computer.Line);
        _ = q.Line!.Say(q.Ask with { Seen = q.Seen > 0 ? q.Seen : null });
    }
}

void Stop(Question q)
{
    lock (door)
    {
        if (q.OnLine) { _ = q.Line!.Say(new { type = "stop", id = q.Ask.Id }); return; } // It ends with the error `stopped`.
        q.Computer?.Stops.Add(q.Ask.Id); // It hears of it when it is back.
        q.Fail("stopped", "The question was stopped.", "");
    }
}

// Laptops sleep and lines break: a computer that was here a moment ago has 75 seconds to come back.
void GiveUp(Question q)
{
    lock (door)
        if (!computers.Values.Any(c => (q.Seen > 0 ? c == q.Computer : c.Account == q.Account)
            && (c.Line != null || DateTime.UtcNow - c.Since < TimeSpan.FromSeconds(75))))
            q.Fail("computer_off", "Your computer is not connected.", "Start ai-porter on it, then ask again.");
}

// A question as it goes out. YOURS: add what you need, such as `system`, which says who the AI is on your site.
record Ask(string Id, string Text, string? After, string? Lang, int? Seen)
{
    public string Type => "ask";
    public bool Remember => true; // The next question can then go on from this one, with `after`.
}

class Question(string account, Ask ask)
{
    public readonly string Account = account;
    public readonly Ask Ask = ask;
    public readonly Channel<JsonObject> Events = Channel.CreateUnbounded<JsonObject>(); // On their way to the page.
    public Computer? Computer; // Who was asked,
    public Line? Line; // on which line,
    public int Seen; // and the number of the last event that came back.
    public bool OnLine => Line != null && Line == Computer?.Line;

    public void Tell(JsonObject e)
    {
        Events.Writer.TryWrite(e);
        if ((string?)e["type"] is "done" or "error") Events.Writer.TryComplete();
    }

    public void Fail(string code, string message, string fix) => Tell(new JsonObject
        { ["type"] = "error", ["id"] = Ask.Id, ["n"] = Seen + 1, ["code"] = code, ["message"] = message, ["fix"] = fix });
}

class Computer(string hash, string account)
{
    public readonly string Hash = hash, Account = account;
    public readonly HashSet<string> Stops = []; // Questions to stop when it is back.
    public Line? Line; // Null while it is away.
    public JsonObject? Status; // The last it said, while it is here.
    public DateTime Since = DateTime.UtcNow; // When it came or went.
}

// One WebSocket, with a whole JSON object to each message.
class Line(WebSocket socket)
{
    static readonly JsonSerializerOptions Json = new(JsonSerializerDefaults.Web) { DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull };
    readonly SemaphoreSlim turn = new(1); // A WebSocket sends one message at a time.

    public int Most = 10_000; // How long a message may be. Strangers have little to say.

    // Never fails: when the line is broken, Hear is what tells.
    public async Task Say(object message)
    {
        using var limit = new CancellationTokenSource(TimeSpan.FromSeconds(30));
        await turn.WaitAsync();
        try { await socket.SendAsync(JsonSerializer.SerializeToUtf8Bytes(message, Json), WebSocketMessageType.Text, true, limit.Token); }
        catch (Exception) { socket.Abort(); }
        finally { turn.Release(); }
    }

    // The next message, or null when the line has closed, broken, or been silent for longer than `patience`.
    public async Task<JsonObject?> Hear(TimeSpan patience)
    {
        using var limit = new CancellationTokenSource();
        var whole = new MemoryStream();
        var part = new byte[16 * 1024];
        try
        {
            while (whole.Length < Most)
            {
                limit.CancelAfter(patience);
                var got = await socket.ReceiveAsync(part, limit.Token);
                if (got.MessageType == WebSocketMessageType.Close) break;
                whole.Write(part, 0, got.Count);
                if (got.EndOfMessage) return JsonNode.Parse(whole.ToArray()) as JsonObject;
            }
        }
        catch (Exception e) when (e is WebSocketException or OperationCanceledException or JsonException) { }
        return null;
    }
}
