package com.example.android.cambodia25.data

import com.example.android.cambodia25.model.Province
import com.google.gson.annotations.SerializedName

// Gson fields mirror the backend JSON names.
data class ApiResponse<T>(val data: T)

data class AuthUser(
    val id: Long,
    val email: String,
    val fullName: String,
    val role: String
)

data class AuthData(
    val user: AuthUser,
    val accessToken: String,
    val refreshToken: String,
    val expiresIn: Long
)

data class LoginRequest(val email: String, val password: String)
data class RegisterRequest(val email: String, val password: String, val fullName: String)
data class RefreshRequest(val refreshToken: String)
data class LogoutRequest(val refreshToken: String)

data class ProvinceListData(val data: List<Province>)
data class ProvincePageData(val data: Province)
