package com.example.android.cambodia25.data

import com.example.android.cambodia25.model.Attraction
import com.example.android.cambodia25.model.Province
import okhttp3.OkHttpClient
import java.util.concurrent.TimeUnit
import retrofit2.Response
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.Header

data class AuthEnvelope(val data: AuthData)
data class LoggedOutEnvelope(val data: LoggedOut)
data class LoggedOut(val loggedOut: Boolean)
data class ProvinceEnvelope(val data: List<Province>)
data class AttractionEnvelope(val data: List<Attraction>)

interface BackendApi {
    @POST("api/v1/auth/register")
    suspend fun register(@Body request: RegisterRequest): Response<AuthEnvelope>

    @POST("api/v1/auth/login")
    suspend fun login(@Body request: LoginRequest): Response<AuthEnvelope>

    @POST("api/v1/auth/refresh")
    suspend fun refresh(@Body request: RefreshRequest): Response<AuthEnvelope>

    @POST("api/v1/auth/logout")
    suspend fun logout(@Body request: LogoutRequest): Response<LoggedOutEnvelope>

    @GET("api/v1/me")
    suspend fun me(@Header("Authorization") authorization: String): Response<ApiResponse<AuthUser>>

    @GET("api/v1/provinces")
    suspend fun provinces(): Response<ProvinceEnvelope>

    @GET("api/v1/attractions?pageSize=100")
    suspend fun attractions(): Response<AttractionEnvelope>
}

object BackendClient {
    private var retrofit: Retrofit? = null

    fun get(): BackendApi {
        return (retrofit ?: Retrofit.Builder()
            .baseUrl(BackendConfig.BASE_URL)
            .client(OkHttpClient.Builder()
                .connectTimeout(5, TimeUnit.SECONDS)
                .readTimeout(10, TimeUnit.SECONDS)
                .build())
            .addConverterFactory(GsonConverterFactory.create())
            .build()
            .also { retrofit = it })
            .create(BackendApi::class.java)
    }
}
