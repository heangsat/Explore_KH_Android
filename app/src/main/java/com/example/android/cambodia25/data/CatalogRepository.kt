package com.example.android.cambodia25.data

import android.content.Context

object CatalogRepository {
    suspend fun load(context: Context): Catalog {
        return try {
            val provinces = BackendClient.get().provinces()
            val attractions = BackendClient.get().attractions()
            if (provinces.isSuccessful && attractions.isSuccessful) {
                val provinceData = provinces.body()?.data
                val attractionData = attractions.body()?.data
                if (!provinceData.isNullOrEmpty() && !attractionData.isNullOrEmpty()) {
                    return Catalog(provinceData, attractionData)
                }
            }
            ExploreCatalog.load(context.applicationContext)
        } catch (_: Exception) {
            ExploreCatalog.load(context.applicationContext)
        }
    }
}
