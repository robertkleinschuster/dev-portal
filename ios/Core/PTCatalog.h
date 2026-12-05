// PTCatalog - the portal's catalog (GET <portal>api/apps, docs/api.md "Catalog"): every published app
// with its details, and which build each device reported (the apps' own update checks send
// ?installed=; iOS lets no app see the others, so this is the only source).
//
// Foundation only (unit-tested on the Mac): no lightweight generics, nothing newer than 10.9.
#import "DPRelease.h"

#pragma clang assume_nonnull begin

typedef NS_ENUM(NSInteger, PTDeviceKind) {
    PTDeviceOther,
    PTDevicePhone,
    PTDevicePad,
    PTDeviceIOS,      // iOS, model unknown (Tailscale doesn't always say): iPhone or iPad
};

// a device that reported builds, by its Tailscale identity
@interface PTDevice : NSObject
@property (nonatomic, readonly, copy) NSString *ID;           // Tailscale's stable node id
@property (nonatomic, readonly, copy) NSString *name;         // its MagicDNS short name
@property (nonatomic, readonly, copy) NSString *os;           // "iOS", ... ("" when unknown)
@property (nonatomic, readonly, copy) NSString *model;        // Apple's identifier ("iPad13,18"; "" when unknown)
@property (nonatomic, readonly, nullable) NSDate *seen;       // its latest report
// from the model identifier (Apple's prefixes "iPhone", "iPad"); without one IOS for os "iOS", else Other
@property (nonatomic, readonly) PTDeviceKind kind;
@end

// one device's reported build of an app
@interface PTInstall : NSObject
@property (nonatomic, readonly, copy) NSString *device;       // a PTDevice's ID
@property (nonatomic, readonly, copy) NSString *build;
@property (nonatomic, readonly, nullable) NSDate *at;
@end

// the build before the current one (what a rollback installs)
@interface PTPrevious : NSObject
@property (nonatomic, readonly, copy) NSString *version, *build;
@property (nonatomic, readonly, copy, nullable) NSString *notes;
@property (nonatomic, readonly, nullable) NSDate *published;
@property (nonatomic, readonly) NSURL *install;               // itms-services link
@end

// how a device's build relates to the published one
typedef NS_ENUM(NSInteger, PTInstallState) {
    PTInstallUnknown,     // the device never reported this app (not installed, or a build from before the reports)
    PTInstallCurrent,     // it runs the published build
    PTInstallBehind,      // it runs another build (older; or newer: the owner rolled back)
};

@interface PTApp : NSObject
@property (nonatomic, readonly) DPRelease *current;           // bundle, name, version, build, notes, install, page
@property (nonatomic, readonly, nullable) NSDate *published;
@property (nonatomic, readonly) long long size;               // bytes of the package (0 = unknown)
@property (nonatomic, readonly, copy, nullable) NSString *minOS;
@property (nonatomic, readonly) BOOL forPhone, forPad;        // UIDeviceFamily
@property (nonatomic, readonly, nullable) NSURL *icon;
@property (nonatomic, readonly, nullable) NSDate *profileExpires;
@property (nonatomic, readonly, nullable) PTPrevious *previous;
@property (nonatomic, readonly) NSArray *installs;            // PTInstall
- (nullable PTInstall *)installOn:(nullable NSString *)deviceID;
- (PTInstallState)stateOn:(nullable NSString *)deviceID;
@end

@interface PTCatalog : NSObject
// nil unless json is the catalog's object; apps that aren't well-formed are left out
+ (nullable instancetype)catalogWithJSON:(nullable id)json;
@property (nonatomic, readonly) NSArray *apps;                // PTApp, by name (as the portal sorts)
@property (nonatomic, readonly) NSArray *devices;             // PTDevice, by name
@property (nonatomic, readonly, copy, nullable) NSString *device;   // the asking device's ID (nil: it never reported)
- (nullable PTDevice *)deviceWithID:(NSString *)ID;
- (nullable PTApp *)appWithBundle:(NSString *)bundle;
// apps whose published build differs from what this device reported (installing them is an update)
- (NSArray *)updatesForThisDevice;
@end

#pragma clang assume_nonnull end
