using System.Text.Json.Serialization;

namespace AbsenSholat.Models
{
    public class ApiResponse<T>
    {
        public string Status { get; set; } = string.Empty;
        public string Message { get; set; } = string.Empty;
        public T? Data { get; set; }
    }
}
    