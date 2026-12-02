package com.example.android.cambodia25

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.rememberCoroutineScope
import com.example.android.cambodia25.data.AuthStore
import com.example.android.cambodia25.data.BackendClient
import com.example.android.cambodia25.data.LoginRequest
import com.example.android.cambodia25.data.LogoutRequest
import com.example.android.cambodia25.data.RegisterRequest
import com.example.android.cambodia25.ui.screen.LoginScreen
import com.example.android.cambodia25.ui.screen.MainScreen
import com.example.android.cambodia25.ui.screen.SignUpScreen
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        setContent {
            val authStore = remember { AuthStore(applicationContext) }
            val scope = rememberCoroutineScope()
            var isLoggedIn by remember { mutableStateOf(authStore.hasSession()) }
            var showSignUp by remember { mutableStateOf(false) }
            var authError by remember { mutableStateOf("") }
            var isAuthLoading by remember { mutableStateOf(false) }

            if (isLoggedIn) {
                MainScreen(onLogout = {
                    scope.launch(Dispatchers.IO) {
                        authStore.refreshToken()?.let { refreshToken ->
                            runCatching {
                                BackendClient.get().logout(LogoutRequest(refreshToken))
                            }
                        }
                        authStore.clear()
                        withContext(Dispatchers.Main) { isLoggedIn = false }
                    }
                })
            } else if (showSignUp) {
                SignUpScreen(
                    onSignUp = { fullName, email, password ->
                        scope.launch(Dispatchers.IO) {
                            withContext(Dispatchers.Main) {
                                isAuthLoading = true
                                authError = ""
                            }
                            val response = runCatching {
                                BackendClient.get().register(RegisterRequest(email, password, fullName))
                            }.getOrNull()

                            withContext(Dispatchers.Main) {
                                isAuthLoading = false
                                if (response?.isSuccessful == true) {
                                    response.body()?.data?.let { auth ->
                                        authStore.save(auth.accessToken, auth.refreshToken)
                                        isLoggedIn = true
                                        showSignUp = false
                                    }
                                } else {
                                    authError = when (response?.code()) {
                                        409 -> "An account with this email already exists."
                                        400 -> "Please check the entered details."
                                        else -> "Could not connect to the server."
                                    }
                                }
                            }
                        }
                    },
                    onBackToLogin = {
                        authError = ""
                        showSignUp = false
                    },
                    errorMessage = authError,
                    isLoading = isAuthLoading
                )
            } else {
                LoginScreen(
                    onSignInSuccess = { email, password ->
                        scope.launch(Dispatchers.IO) {
                            withContext(Dispatchers.Main) {
                                isAuthLoading = true
                                authError = ""
                            }
                            val response = runCatching {
                                BackendClient.get().login(LoginRequest(email.trim(), password))
                            }.getOrNull()

                            withContext(Dispatchers.Main) {
                                isAuthLoading = false
                                if (response?.isSuccessful == true) {
                                    response.body()?.data?.let { auth ->
                                        authStore.save(auth.accessToken, auth.refreshToken)
                                        isLoggedIn = true
                                    }
                                } else {
                                    authError = when (response?.code()) {
                                        401 -> "Email or password is incorrect."
                                        else -> "Could not connect to the server."
                                    }
                                }
                            }
                        }
                    },
                    onSignUpClick = {
                        authError = ""
                        showSignUp = true
                    },
                    errorMessage = authError,
                    isLoading = isAuthLoading
                )
            }
        }
    }
}
