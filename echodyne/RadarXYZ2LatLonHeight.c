/**
 *
 * @file RadarXYZ2LatLonHeight.c
 * @author Katie Elliott
 * @brief Functions to convert data from the DAA to GPS coordinates.
 *
 * @section COPYRIGHT
 * Copyright � 2018 Echodyne, Inc
 *
 * @license LICENSE
 * �Government Purpose License Rights� means the rights to use, test and evaluate,
 * modify, reproduce, release, perform, display, or disclose * the Data for United
 * States Government purposes only.It also includes the right to release and
 * disclose the Data outside the Government * to an authorized person who has
 * executed a non - disclosure agreement.United States Government purposes include
 * Foreign and Military Sales purposes.
 * DHS OTHER TRANSACTION AGREEMENT(OTA) NO.: 70RSAT18T00000004
 *
 **/

#include "RadarXYZ2LatLonHeight.h"
#include <math.h>
#include <stdio.h>

// forward declarations
void Rotd(double ux, double uy, double uz, double t, double R[N][N]);
void metersToLatLon(double n, double e, double lat0, double lon0, double* latOut, double* lonOut);

// constants
#define RADIUS_EARTH    6378137
#define PI              3.141592653589793


/**
* @brief Main public interface to convert XYZ data from the radar to absolute coordinates.
* 
* This function is based on the Matlab script of the same name:
*      function[lat, lon, height] = radarXYZ2LatLonHeight(x, y, z, bearing, pitch, lat0, lon0, alt0)
*          pxyz = [x; y; z];
*          pnue = Rotd([0; 1; 0], 90 - bearing) * Rotd([1; 0; 0], -pitch) * pxyz;
*          [lon, lat] = metersToLatLon(pnue(1), pnue(3), lat0, lon0);
*          height = pnue(2) + alt0;
*
* @param[in] x - estimated x coordinate (in meters) of point to be transformed
* @param[in] y - estimated y coordinate (in meters) of point to be transformed
* @param[in] z - estimated z coordinate (in meters) of point to be transformed
* @param[in] bearing - angle (in degrees) from north of broadside. increasing in clockwise toward east
* @param[in] pitch - tilt (in degrees) about x-axis from horizontal of broadside
* @param[in] lat0 - initial latitude location of radar (degrees)
* @param[in] lon0 - initial longitude location of radar (degrees)
* @param[in] alt0 - initial height of radar (meters above mean sea level)
*
* @param[out] lat - absolute latitude (degrees) location of the point at xyz
* @param[out] lon - absolute longitude (degrees) location of the point at xyz
* @param[out] height - absolute height (meters) of the point xyz
*/
void radarXYZ2LatLonHeight(double x, double y, double z, double bearing,
    double pitch, double lat0, double lon0, double alt0,
    double* lat, double* lon, double* height)
{
    double R1[N][N];
    double R2[N][N];
    double pxyz[N];
    double pnue[N];

    pxyz[0] = x;
    pxyz[1] = y;
    pxyz[2] = z;

    // pnue = Rotd([0;1;0],90-bearing) * Rotd([1;0;0],-pitch) * pxyz;
    Rotd(0, 1, 0, 90 - bearing, R1);
    Rotd(1, 0, 0, -pitch, R2);

    // pnue = Rotd([0;1;0],90-bearing) * Rotd([1;0;0],-pitch) * pxyz;
    // pnue = R1                       * R2                   * pxyz
    double tmp;
    for (int i = 0; i < N; i++)
    {
        pnue[i] = 0.0;
        for (int j = 0; j < N; j++)
        {
            tmp = 0.0;
            for (int k = 0; k < N; k++)
            {
                tmp += R1[i][k] * R2[k][j];
            }
            pnue[i] += tmp * pxyz[j];
        }
    }

    // [lon, lat] = metersToLatLon(pnue(1), pnue(3), lat0, lon0);
    metersToLatLon(pnue[0], pnue[2], lat0, lon0, lat, lon);

    *height = pnue[1] + alt0;

}


/**
* @brief Main public interface to calculate the heading from the track data.
*
* This function is based on the following Matlab snippet:
*     pvxyz = [[trk_data(idx).velxest];[trk_data(idx).velyest];[trk_data(idx).velzest]];
*     pvnue = Rotd([0;1;0],90-DAAConfig.orientation.yaw) * Rotd([1;0;0],-DAAConfig.orientation.pitch) * pvxyz;
*     vx = pvnue(3,:);% east
*     vy = pvnue(1,:);% north
*
*     az_2 = atan2(vx',vy');
*     ii = find(az_2<0);
*     az2 = az_2;
*     az2(ii) = 2*pi+az2(ii);
*     azdeg2 = az2 * 180/pi;
*
*     heading2(idx)=azdeg2;
*
* @param[in] velxest - estimated x velocity (in m/s)
* @param[in] velyest - estimated y velocity (in m/s)
* @param[in] velzest - estimated z velocity (in m/s)
* @param[in] bearing - angle (in degrees) from north of broadside. increasing in clockwise toward east (yaw)
* @param[in] pitch - tilt (in degrees) about x-axis from horizontal of broadside
*
* @return - heading
*/
double CalculateHeading(double velxest, double velyest, double velzest, double bearing, double pitch)
{
    double R1[N][N];
    double R2[N][N];
    double pvxyz[N];
    double pvnue[N];

    pvxyz[0] = velxest;
    pvxyz[1] = velyest;
    pvxyz[2] = velzest;
    
    // pvnue = Rotd([0; 1; 0], 90 - DAAConfig.orientation.yaw) * Rotd([1; 0; 0], -DAAConfig.orientation.pitch) * pvxyz;
    Rotd(0, 1, 0, 90 - bearing, R1);
    Rotd(1, 0, 0, -pitch, R2);

    // pvnue = Rotd([0; 1; 0], 90 - DAAConfig.orientation.yaw) * Rotd([1; 0; 0], -DAAConfig.orientation.pitch) * pvxyz;
    // vx = pvnue(3, :); % east
    // vy = pvnue(1, :); % north
    double tmp;
    for (int i = 0; i < N; i++)
    {
        pvnue[i] = 0.0;
        for (int j = 0; j < N; j++)
        {
            tmp = 0.0;
            for (int k = 0; k < N; k++)
            {
                tmp += R1[i][k] * R2[k][j];
            }
            pvnue[i] += tmp * pvxyz[j];
        }
    }

    // vx = pvnue(3,:);% east
    // vy = pvnue(1, :); % north
    // az_2 = atan2(vx',vy');
    double az = atan2(pvnue[2], pvnue[0]);
    
    if (az < 0)
    {
        az += 2 * PI;
    }

    double heading = az * 180 / PI;
    return heading;
}

/**
* @brief Helper function to convert meters to latitude and longitude.
*
* This function is based on the Matlab script of the same name:
*      function[lon, lat] = metersToLatLon(n, e, lat0, lon0)
*          Rearth = 6378137; %radius of the earth at equator
*          Rlat = Rearth * cosd(lat0); %radius of constant - latitude circle around the earth at lat0
*          lat = (n . / Rearth) * 180 / pi + lat0;
*          lon = (e . / Rlat) * 180 / pi + lon0;
*
* @param[in] n - 
* @param[in] e - 
* @param[in] lat0 - latitude location of radar (degrees)
* @param[in] lon0 - longitude location of radar (degrees)
*
* @param[out] latOut - latitude (degrees) location of the point at xyz
* @param[out] lonOut - longitude (degrees) location of the point at xyz
*/
void metersToLatLon(double n, double e, double lat0, double lon0, double* latOut, double* lonOut)
{
    double Rlat = RADIUS_EARTH * cos((double)lat0 * PI / 180);
    *latOut = (n / RADIUS_EARTH) * 180 / PI + lat0;
    *lonOut = (e / Rlat) * 180 / PI + lon0;
}


/**
* @brief Helper function to create the rotation matrix required to convert to gps coordinates.
*
* This function is based on the Matlab script of the same name:
*      function R = Rotd(u, t)
*          cost = cosd(t);
*          sint = sind(t);
*          ux = u(1);
*          uy = u(2);
*          uz = u(3);
*          
*          R = [cost + ux ^ 2 * (1 - cost), ux*uy*(1 - cost) - uz * sint, ux*uz*(1 - cost) + uy * sint; ...
*               uy*ux*(1 - cost) + uz * sint, cost + uy ^ 2 * (1 - cost), uy*uz*(1 - cost) - ux * sint; ...
*               uz*ux*(1 - cost) - uy * sint, uz*uy*(1 - cost) + ux * sint, cost + uz ^ 2 * (1 - cost)];
*
* @param[in] ux - x coordinate of the unit vector
* @param[in] uy - y coordinate of the unit vecotr
* @param[in] uz - z coordinate of the unit vecotr
* @param[in] t - 
*
* @param[out] R - 3x3 matrix result 
*/
void Rotd(double ux, double uy, double uz, double t, double R[N][N])
{
    double tRad = t * PI / 180;
    double cost = cos(tRad);
    double sint = sin(tRad);

    // Note for future optimization: uz is always 0, so no need for those multiplications. 

    R[0][0] = cost + ux * ux * (1.0 - cost);
    R[0][1] = ux * uy * (1.0 - cost) - uz * sint;
    R[0][2] = ux * uz * (1.0 - cost) + uy * sint;
    R[1][0] = uy * ux * (1.0 - cost) + uz * sint;
    R[1][1] = cost + uy * uy * (1.0 - cost);
    R[1][2] = uy * uz * (1.0 - cost) - ux * sint;
    R[2][0] = uz * ux * (1.0 - cost) - uy * sint;
    R[2][1] = uz * uy * (1.0 - cost) + ux * sint;
    R[2][2] = cost + uz * uz * (1.0 - cost);


}
