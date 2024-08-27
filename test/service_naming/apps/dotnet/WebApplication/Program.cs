var app = WebApplication.CreateBuilder(args).Build();

app.MapGet("/payment-service/", () =>
{
    return "Hello World";
})
.WithName("PaymentService")
.WithOpenApi();

app.Run();
