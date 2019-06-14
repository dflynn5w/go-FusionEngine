/**
* @file RadarXYZ2LatLonHeight.h
* @author Katie Elliott
* @brief Functions to convert data from the DAA to GPS coordinates.
*
* @section COPYRIGHT
* Copyright � 2018 Echodyne, Inc
*
* @license LICENSE
* �Government Purpose License Rights� means the rights to use, test and evaluate,
* modify, reproduce, release, perform, display, or disclose * the Data for United
* States Government purposes only.  It also includes the right to release and
* disclose the Data outside the Government * to an authorized person who has
* executed a non-disclosure agreement.  United States Government purposes include
* Foreign and Military Sales purposes.
* DHS OTHER TRANSACTION AGREEMENT (OTA) NO.: 70RSAT18T00000004
*
**/
#ifndef RADARXYZ_2_LATLONHEIGHT_H_



#define N   3

void radarXYZ2LatLonHeight(double x, double y, double z, double bearing,
    double pitch, double lat0, double lon0, double alt0,
    double* lat, double* lon, double* height);

double CalculateHeading(double velxest, double velyest, double velzest, double bearing, double pitch);


#endif



