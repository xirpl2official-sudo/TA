// ApiClient.cs
using System;
using System.Net.Http;
using System.Text;
using System.Text.Json;
using System.Threading.Tasks;
using System.Windows;
using AbsenSholat.Models;

namespace AbsenSholat
{
    public class ApiClient : IDisposable
    {
        private readonly HttpClient _httpClient;
        private const string BaseUrl = "http://localhost:8080/api";
        private bool _disposed = false;

        public ApiClient()
        {
            _httpClient = new HttpClient();
            _httpClient.DefaultRequestHeaders.Add("Accept", "application/json");
        }

        private async Task<T> DeserializeApiResponse<T>(HttpResponseMessage response)
        {
            var content = await response.Content.ReadAsStringAsync();
            var options = new JsonSerializerOptions { PropertyNameCaseInsensitive = true };
            var apiResponse = JsonSerializer.Deserialize<ApiResponse<T>>(content, options);
            return apiResponse.Data!;
        }

        // === SISWA (hanya profil, tanpa email/password) ===

        public async Task<List<Siswa>> GetAllSiswaAsync()
        {
            var response = await _httpClient.GetAsync($"{BaseUrl}/siswa");
            response.EnsureSuccessStatusCode();
            return await DeserializeApiResponse<List<Siswa>>(response);
        }

        public async Task<Siswa> GetSiswaByNisAsync(string nis)
        {
            if (string.IsNullOrWhiteSpace(nis))
                throw new ArgumentException("NIS tidak boleh kosong", nameof(nis));

            var response = await _httpClient.GetAsync($"{BaseUrl}/siswa/{nis}");
            response.EnsureSuccessStatusCode();
            return await DeserializeApiResponse<Siswa>(response);
        }

        public async Task<bool> CheckApiStatusAsync()
        {
            try
            {
                var response = await _httpClient.GetAsync($"{BaseUrl}/status");
                var content = await response.Content.ReadAsStringAsync();
                var options = new JsonSerializerOptions { PropertyNameCaseInsensitive = true };
                var apiResponse = JsonSerializer.Deserialize<ApiResponse<object>>(content, options);
                return apiResponse?.Status == "success";
            }
            catch
            {
                return false;
            }
        }

        // === REGISTRASI & LOGIN ===

        public async Task<AkunLogin> RegisterAsync(string nis, string password, string email)
        {
            if (string.IsNullOrWhiteSpace(nis) || string.IsNullOrWhiteSpace(password) || string.IsNullOrWhiteSpace(email))
                throw new ArgumentException("NIS, password, dan email wajib diisi.");

            var payload = new { nis, password, email };
            var json = JsonSerializer.Serialize(payload);
            var content = new StringContent(json, Encoding.UTF8, "application/json");
            var response = await _httpClient.PostAsync($"{BaseUrl}/register", content);

            if (response.IsSuccessStatusCode)
                return await DeserializeApiResponse<AkunLogin>(response);
            else
            {
                var errorContent = await response.Content.ReadAsStringAsync();
                throw new HttpRequestException($"Registrasi gagal. Status: {response.StatusCode}. Detail: {errorContent}");
            }
        }

        public async Task<LoginResponse> LoginAsync(string nis, string password)
        {
            if (string.IsNullOrWhiteSpace(nis) || string.IsNullOrWhiteSpace(password))
                throw new ArgumentException("NIS dan password wajib diisi.");

            var payload = new { nis, password };
            var json = JsonSerializer.Serialize(payload);
            var content = new StringContent(json, Encoding.UTF8, "application/json");
            var response = await _httpClient.PostAsync($"{BaseUrl}/login", content);

            //MessageBox.Show(await response.Content.ReadAsStringAsync());

            if (response.IsSuccessStatusCode)
                return await DeserializeApiResponse<LoginResponse>(response);
            else
            {
                var errorContent = await response.Content.ReadAsStringAsync();
                throw new HttpRequestException($"Login gagal. Status: {response.StatusCode}. Detail: {errorContent}");
            }
        }

        // === DISPOSAL ===

        public void Dispose()
        {
            if (!_disposed)
            {
                _httpClient?.Dispose();
                _disposed = true;
            }
        }
    }
}