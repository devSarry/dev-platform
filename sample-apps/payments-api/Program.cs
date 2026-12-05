using System.Text.Json;
using System.Text.Json.Serialization;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Logging;

foreach (var arg in args)
{
    if (arg is not ("--migrate" or "--report"))
    {
        continue;
    }

    var mode = arg[2..];
    Console.WriteLine($"{mode}: start");
    await Task.Delay(TimeSpan.FromSeconds(2));
    Console.WriteLine($"{mode}: done");
    return 0;
}

var builder = WebApplication.CreateSlimBuilder(args);
builder.WebHost.UseUrls($"http://0.0.0.0:{Config.Get("PORT", "8080")}");
var app = builder.Build();

app.MapGet("/healthz", () => Results.Json(new HealthResponse("ok"), AppJson.Default.HealthResponse));

app.MapGet("/", () => Results.Json(
    new IndexResponse(
        "payments-api",
        Config.Get("PLATFORM_TENANT", "local"),
        Config.Get("PLATFORM_ENV", "local"),
        Config.Get("GREETING", "hello")),
    AppJson.Default.IndexResponse));

app.MapPost("/events", async (HttpContext context) =>
{
    var cloudEvent = await CloudEventInfo.ReadAsync(context);
    app.Logger.LogInformation(
        "cloud event type={Type} id={Id} source={Source}",
        cloudEvent.Type, cloudEvent.Id, cloudEvent.Source);

    return Results.Accepted();
});

app.Run();
return 0;

internal static class Config
{
    public static string Get(string name, string fallback) =>
        Environment.GetEnvironmentVariable(name) is { Length: > 0 } value ? value : fallback;
}

internal readonly record struct CloudEventInfo(string? Type, string? Id, string? Source)
{
    public static async Task<CloudEventInfo> ReadAsync(HttpContext context)
    {
        var headers = context.Request.Headers;
        var type = headers["ce-type"].FirstOrDefault();
        var id = headers["ce-id"].FirstOrDefault();
        var source = headers["ce-source"].FirstOrDefault();

        if (type is null &&
            context.Request.ContentType?.StartsWith("application/cloudevents+json", StringComparison.OrdinalIgnoreCase) == true)
        {
            using var document = await JsonDocument.ParseAsync(context.Request.Body);
            var root = document.RootElement;
            type = root.TryGetProperty("type", out var typeElement) ? typeElement.GetString() : type;
            id = root.TryGetProperty("id", out var idElement) ? idElement.GetString() : id;
            source = root.TryGetProperty("source", out var sourceElement) ? sourceElement.GetString() : source;
        }

        return new CloudEventInfo(type, id, source);
    }
}

internal sealed record HealthResponse(string Status);

internal sealed record IndexResponse(string App, string Tenant, string Env, string Message);

[JsonSourceGenerationOptions(PropertyNamingPolicy = JsonKnownNamingPolicy.CamelCase)]
[JsonSerializable(typeof(HealthResponse))]
[JsonSerializable(typeof(IndexResponse))]
internal partial class AppJson : JsonSerializerContext
{
}
